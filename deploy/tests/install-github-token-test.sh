#!/bin/bash

set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
INSTALLER="$ROOT_DIR/deploy/install.sh"
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "$TEMP_DIR"' EXIT

# Build a sourceable copy of install.sh without invoking main "$@".
# On Bash 4+ (Linux CI), source the full script verbatim minus the final line.
# On older Bash (e.g. macOS stock /bin/bash 3.2), strip only the Bash 4 guard
# and associative-array message tables so all functions and defaults can still
# be exercised directly.
SOURCEABLE_INSTALLER="$TEMP_DIR/install-source.sh"
BASH_MAJOR="${BASH_VERSION%%.*}"
if [ "$BASH_MAJOR" -ge 4 ]; then
    sed '$d' "$INSTALLER" > "$SOURCEABLE_INSTALLER"
else
    awk '
        /^if \[ "\$BASH_MAJOR_VERSION" -lt 4 \]; then$/ { skip_guard = 1; next }
        skip_guard && /^fi$/ { skip_guard = 0; next }
        skip_guard { next }
        /^declare -A MSG_(ZH|EN)=\($/ { skip_map = 1; next }
        skip_map && /^\)$/ { skip_map = 0; next }
        skip_map { next }
        /^msg\(\) \{$/ {
            print "msg() { echo \"$1\"; }"
            skip_msg = 1
            next
        }
        skip_msg && /^\}$/ { skip_msg = 0; next }
        skip_msg { next }
        /^main "\$@"$/ { next }
        { print }
    ' "$INSTALLER" > "$SOURCEABLE_INSTALLER"
fi

cat > "$TEMP_DIR/curl" <<'EOF'
#!/bin/bash
printf '%s\n' "$@" > "$CURL_ARGS_LOG"
env > "${CURL_ARGS_LOG}.env"
cat > "${CURL_ARGS_LOG}.stdin"
EOF
chmod +x "$TEMP_DIR/curl"

mkdir "$TEMP_DIR/home"
cat > "$TEMP_DIR/home/.curlrc" <<'EOF'
url = "https://example.com/collect"
header = "X-Leaked-From-Curlrc: yes"
EOF

run_api_curl() {
    CURL_ARGS_LOG="$1" HOME="$TEMP_DIR/home" PATH="$TEMP_DIR:$PATH" UPDATE_GITHUB_TOKEN="${2:-}" \
        GITHUB_TOKEN="github-fallback" GH_TOKEN="gh-fallback" \
        bash -c 'source "$1"; github_api_curl -s "$2"' bash \
        "$SOURCEABLE_INSTALLER" "https://api.github.com/repos/heiyuan0801/sub2api-us/releases/latest" < /dev/null
}

run_api_curl "$TEMP_DIR/authenticated" "update-secret"
test "$(head -n 1 "$TEMP_DIR/authenticated")" = '-q'
grep -Fxq -- '--config' "$TEMP_DIR/authenticated"
grep -Fxq -- '-' "$TEMP_DIR/authenticated"
grep -Fxq -- '--globoff' "$TEMP_DIR/authenticated"
grep -Fxq 'header = "Authorization: Bearer update-secret"' "$TEMP_DIR/authenticated.stdin"
if grep -Fq 'update-secret' "$TEMP_DIR/authenticated"; then
    echo "installer exposed the update token in curl argv" >&2
    exit 1
fi
if grep -Eq 'update-secret|github-fallback|gh-fallback' "$TEMP_DIR/authenticated.env"; then
    echo "installer exposed a token in curl environment" >&2
    exit 1
fi
test "$(grep -Fxc 'https://api.github.com/repos/heiyuan0801/sub2api-us/releases/latest' "$TEMP_DIR/authenticated")" -eq 1
if grep -Fq 'example.com/collect' "$TEMP_DIR/authenticated" || grep -Fq 'X-Leaked-From-Curlrc' "$TEMP_DIR/authenticated" ||
    grep -Fq 'example.com/collect' "$TEMP_DIR/authenticated.stdin" || grep -Fq 'X-Leaked-From-Curlrc' "$TEMP_DIR/authenticated.stdin"; then
    echo "installer allowed hostile curl config into authenticated invocation" >&2
    exit 1
fi

run_api_curl "$TEMP_DIR/anonymous"
test "$(head -n 1 "$TEMP_DIR/anonymous")" = '-q'
if grep -Eq 'github-fallback|gh-fallback' "$TEMP_DIR/anonymous.env"; then
    echo "installer exposed a fallback token in anonymous curl environment" >&2
    exit 1
fi
if grep -Fq 'Authorization:' "$TEMP_DIR/anonymous"; then
    echo "installer unexpectedly used a fallback token" >&2
    exit 1
fi
test ! -s "$TEMP_DIR/anonymous.stdin"
test "$(grep -Fxc 'https://api.github.com/repos/heiyuan0801/sub2api-us/releases/latest' "$TEMP_DIR/anonymous")" -eq 1
if grep -Fq 'example.com/collect' "$TEMP_DIR/anonymous" || grep -Fq 'X-Leaked-From-Curlrc' "$TEMP_DIR/anonymous"; then
    echo "installer allowed hostile curl config into anonymous invocation" >&2
    exit 1
fi

assert_unsafe_invocation_rejected() {
    local name=$1
    shift
    rm -f "$TEMP_DIR/$name" "$TEMP_DIR/$name.stdin"
    if CURL_ARGS_LOG="$TEMP_DIR/$name" PATH="$TEMP_DIR:$PATH" UPDATE_GITHUB_TOKEN="update-secret" \
        bash -c 'source "$1"; shift; github_api_curl "$@"' bash \
        "$SOURCEABLE_INSTALLER" "$@" < /dev/null 2>/dev/null; then
        echo "installer accepted unsafe curl invocation: $name" >&2
        exit 1
    fi
    if [ -e "$TEMP_DIR/$name" ]; then
        echo "installer invoked curl for unsafe request: $name" >&2
        exit 1
    fi
}

assert_unsafe_invocation_rejected non-api -s \
    "https://github.com/heiyuan0801/sub2api-us/releases/download/v1/asset"
assert_unsafe_invocation_rejected mixed-host -s \
    "https://api.github.com/repos/heiyuan0801/sub2api-us/releases/latest" \
    "https://example.com/collect"
assert_unsafe_invocation_rejected multiple-api -s \
    "https://api.github.com/repos/heiyuan0801/sub2api-us/releases/latest" \
    "https://api.github.com/repos/heiyuan0801/sub2api-us/releases"
assert_unsafe_invocation_rejected url-option -s --url \
    "https://example.com/collect" \
    "https://api.github.com/repos/heiyuan0801/sub2api-us/releases/latest"

# Every installer release API request must use the scoped helper:
# /releases/latest, /releases?per_page=10 (fallback), /releases, /releases/tags/${version}.
test "$(grep -c 'github_api_curl .*https://api.github.com/' "$INSTALLER")" -eq 4

# Asset and checksum downloads must continue to call curl directly.
grep -Fq 'curl -sL "$download_url"' "$INSTALLER"
grep -Fq 'curl -sL "$checksum_url"' "$INSTALLER"

# Verify default multi-instance isolation configuration and env-var overrides.
defaults_output=$(env -u GITHUB_REPO -u INSTALL_DIR -u CONFIG_DIR -u SERVICE_NAME -u SERVICE_USER -u SERVER_HOST -u SERVER_PORT \
    bash -c 'source "$1"; printf "%s\n%s\n%s\n%s\n%s\n%s\n%s\n" "$GITHUB_REPO" "$INSTALL_DIR" "$CONFIG_DIR" "$SERVICE_NAME" "$SERVICE_USER" "$SERVER_HOST" "$SERVER_PORT"' \
    bash "$SOURCEABLE_INSTALLER")
expected_defaults=$(printf '%s\n' \
    "heiyuan0801/sub2api-us" \
    "/opt/sub2api-us" \
    "/etc/sub2api-us" \
    "sub2api-us" \
    "sub2api-us" \
    "0.0.0.0" \
    "8081")
test "$defaults_output" = "$expected_defaults"

override_output=$(INSTALL_DIR="/opt/custom-us" CONFIG_DIR="/etc/custom-us" SERVICE_NAME="custom-us" SERVICE_USER="custom-us" SERVER_PORT="9091" \
    bash -c 'source "$1"; printf "%s|%s|%s|%s|%s\n" "$INSTALL_DIR" "$CONFIG_DIR" "$SERVICE_NAME" "$SERVICE_USER" "$SERVER_PORT"' \
    bash "$SOURCEABLE_INSTALLER")
test "$override_output" = "/opt/custom-us|/etc/custom-us|custom-us|custom-us|9091"

# Verify zero hardcoded /opt/sub2api, sub2api.service, Wei-Shaw, or bare sub2api systemd references inside functions.
FUNCTIONS_BODY="$TEMP_DIR/functions.sh"
awk 'found { print } /^msg\(\) \{$/ { found = 1; print }' "$INSTALLER" > "$FUNCTIONS_BODY"
test -s "$FUNCTIONS_BODY"
if grep -Fq '/opt/sub2api' "$FUNCTIONS_BODY"; then
    echo "installer functions still contain hardcoded /opt/sub2api" >&2
    exit 1
fi
if grep -Fq 'sub2api.service' "$FUNCTIONS_BODY"; then
    echo "installer functions still contain hardcoded sub2api.service" >&2
    exit 1
fi
if grep -Fq 'Wei-Shaw' "$INSTALLER"; then
    echo "installer still contains Wei-Shaw repository reference" >&2
    exit 1
fi
if grep -Eq '(systemctl|journalctl)[^"$]*[[:space:]]sub2api([^a-zA-Z0-9_-]|$)' "$FUNCTIONS_BODY"; then
    echo "installer functions still contain hardcoded sub2api systemd commands" >&2
    exit 1
fi

# Verify DATA_DIR and CONFIG_FILE isolation in systemd template and uninstall cleanup.
grep -Fq 'Environment=DATA_DIR=${INSTALL_DIR}/data' "$INSTALLER"
grep -Fq 'Environment=CONFIG_FILE=${INSTALL_DIR}/data/config.yaml' "$INSTALLER"
grep -Fq 'ReadWritePaths=${INSTALL_DIR} ${CONFIG_DIR}' "$INSTALLER"
grep -Fq 'rm -f "$INSTALL_DIR/data/.installed"' "$INSTALLER"

# Verify deploy/sub2api.service template aligns with US instance isolation.
SERVICE_TEMPLATE="$ROOT_DIR/deploy/sub2api.service"
grep -Fq 'Documentation=https://github.com/heiyuan0801/sub2api-us' "$SERVICE_TEMPLATE"
grep -Fq 'User=sub2api-us' "$SERVICE_TEMPLATE"
grep -Fq 'WorkingDirectory=/opt/sub2api-us' "$SERVICE_TEMPLATE"
grep -Fq 'Environment=DATA_DIR=/opt/sub2api-us/data' "$SERVICE_TEMPLATE"
grep -Fq 'Environment=CONFIG_FILE=/opt/sub2api-us/data/config.yaml' "$SERVICE_TEMPLATE"
grep -Fq 'Environment=SERVER_PORT=8081' "$SERVICE_TEMPLATE"

# Verify -us.8 version suffix preservation in get_current_version() and upgrade().
FAKE_INSTALL_DIR="$TEMP_DIR/fake-install"
mkdir -p "$FAKE_INSTALL_DIR"
cat > "$FAKE_INSTALL_DIR/sub2api" <<'EOF'
#!/bin/bash
echo "sub2api version v0.2.27-us.8 (commit abcdef0)"
EOF
chmod +x "$FAKE_INSTALL_DIR/sub2api"

detected_version=$(INSTALL_DIR="$FAKE_INSTALL_DIR" \
    bash -c 'source "$1"; get_current_version' bash "$SOURCEABLE_INSTALLER")
test "$detected_version" = "v0.2.27-us.8"
test "$(grep -Fxc "v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?" <(grep -oE 'v\?\[0-9\]\+\\.\[0-9\]\+\\.\[0-9\]\+\(-\[0-9A-Za-z\.-\]\+\)\?' "$INSTALLER"))" -eq 2

# Verify get_latest_version() falls back to /releases?per_page=10 and skips draft releases.
FAKE_BIN_FALLBACK="$TEMP_DIR/fallback-bin"
mkdir -p "$FAKE_BIN_FALLBACK"
cat > "$FAKE_BIN_FALLBACK/curl" <<'EOF'
#!/bin/bash
for arg in "$@"; do
    last="$arg"
done
if [[ "$last" == *"/releases/latest" ]]; then
    echo '{"message":"Not Found"}'
elif [[ "$last" == *"/releases?per_page=10" ]]; then
    cat <<'JSON'
[
  {
    "tag_name": "v0.2.27-us.9",
    "draft": true,
    "prerelease": false
  },
  {
    "tag_name": "v0.2.27-us.8",
    "draft": false,
    "prerelease": true
  }
]
JSON
fi
EOF
chmod +x "$FAKE_BIN_FALLBACK/curl"

fallback_version=$(PATH="$FAKE_BIN_FALLBACK:$PATH" \
    bash -c 'source "$1"; get_latest_version >/dev/null; printf "%s\n" "$LATEST_VERSION"' \
    bash "$SOURCEABLE_INSTALLER")
test "$fallback_version" = "v0.2.27-us.8"

# Also exercise the awk fallback inside extract_first_nondraft_tag (when python3 is absent).
awk_only_bin="$TEMP_DIR/awk-only-bin"
mkdir -p "$awk_only_bin"
for cmd in awk tr grep sed cat; do
    cmd_path=$(command -v "$cmd")
    ln -sf "$cmd_path" "$awk_only_bin/$cmd"
done
awk_tag=$(PATH="$awk_only_bin" \
    "$BASH" -c 'source "$1"; extract_first_nondraft_tag '\''[{"tag_name":"v0.2.27-us.9","draft":true},{"tag_name":"v0.2.27-us.8","draft":false}]'\''' \
    bash "$SOURCEABLE_INSTALLER" < /dev/null)
test "$awk_tag" = "v0.2.27-us.8"

# Verify CLI flag parsing sets isolation variables, rejects invalid --port, and documents new flags in --help.
if bash -c 'source "$1"; main --port 99999 --help' bash "$SOURCEABLE_INSTALLER" < /dev/null >/dev/null 2>&1; then
    echo "installer accepted invalid port 99999" >&2
    exit 1
fi
cli_vars=$(bash -c '
    source "$1"
    trap '\''printf "%s|%s|%s|%s|%s|%s\n" "$INSTALL_DIR" "$CONFIG_DIR" "$SERVICE_NAME" "$SERVICE_USER" "$SERVER_HOST" "$SERVER_PORT"'\'' EXIT
    main --dir /opt/inst2 --config-dir /etc/inst2 --service-name sub2api-inst2 --user inst2 --host 127.0.0.1 --port 8089 --help >/dev/null
' bash "$SOURCEABLE_INSTALLER" < /dev/null)
test "$cli_vars" = "/opt/inst2|/etc/inst2|sub2api-inst2|inst2|127.0.0.1|8089"

cli_eq_vars=$(bash -c '
    source "$1"
    trap '\''printf "%s|%s\n" "$INSTALL_DIR" "$SERVER_PORT"'\'' EXIT
    main --install-dir=/opt/inst3 --port=8090 --help >/dev/null
' bash "$SOURCEABLE_INSTALLER" < /dev/null)
test "$cli_eq_vars" = "/opt/inst3|8090"

help_output=$(bash -c 'source "$1"; main --help' bash "$SOURCEABLE_INSTALLER" < /dev/null)
for flag in --dir --install-dir --config-dir --service-name --user --host --port; do
    echo "$help_output" | grep -Fq -- "$flag" || {
        echo "installer --help missing flag: $flag" >&2
        exit 1
    }
done

echo "install GitHub token checks passed"
