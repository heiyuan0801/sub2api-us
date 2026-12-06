-- Seed 5 Answer-First GEO + SEO starter blog articles across 9 locales (en + ja, de, fr, es, ko, pt-BR, zh, zh-TW).
-- 100% idempotent via ON CONFLICT DO NOTHING; existing or operator-edited posts are never overwritten.
-- source_hash values match backend/internal/service/blog_translation.go (BlogSourceHash) so Admin Auto-Translate works seamlessly.

-- Article 1: reduce-claude-code-api-cost-guide
WITH inserted_post AS (
    INSERT INTO blog_posts (slug, title, description, markdown, revision, status, locale, updated_at)
    VALUES (
        'reduce-claude-code-api-cost-guide',
        $p1_en_t$How to Cut Claude Code API Costs by 50%+ Without Changing Workflows$p1_en_t$,
        $p1_en_d$Lower your Claude Code API bills with a drop-in Anthropic-compatible gateway, prompt caching, and per-key USD spend caps. Includes macOS, Linux, and Windows setup.$p1_en_d$,
        $p1_en_m$## Quick Answer

**You can cut Claude Code API costs by 50% or more in under three minutes by setting `ANTHROPIC_BASE_URL` and `ANTHROPIC_AUTH_TOKEN` to an Anthropic-compatible unified gateway with discounted group rates and full prompt caching support.** You keep the exact same Claude Code CLI, slash commands, tool calls, and IDE workflows while adding hard per-key USD spend caps to prevent surprise bills.

---

## Why Claude Code Bills Escalate Quickly

Agentic coding loops send large repository snapshots, tool schemas, and multi-turn conversation history on every iteration. Even a single complex refactoring session can process millions of input tokens. Paying full retail list rates without caching visibility or hard spend limits turns daily coding into an unpredictable expense.

## Cost Comparison: Official API vs. Discounted Unified Gateway

The table below illustrates how discounted group pricing combined with Anthropic prompt caching reduces effective spend across typical Claude Code workloads (check live per-model multipliers anytime in the [Model Plaza](/model-plaza)):

| Workload Profile | Official List Rate Approach | Unified Gateway + Group Rate | Key Savings Mechanism |
| --- | --- | --- | --- |
| Heavy repo refactoring (Claude Opus / Sonnet) | Full retail per-1M token pricing | Up to 40%–60% lower effective multiplier | Group-rate discount on input & output |
| Multi-turn agent loops (cached context) | Standard prompt cache read fees | Full cache read passthrough + group discount | Compounded savings on repeated context |
| Quick edits & test generation (Claude Haiku) | Retail fast-model token rates | Discounted fast-tier group pricing | Low-cost routing for routine sub-tasks |
| Budget overrun protection | Organization-wide billing alerts only | Hard per-key daily & total USD Spend Caps | Instant cutoff before runaway loops |

---

## 3-Minute Drop-In Setup for Claude Code

First, create a dedicated API key with a safety spend limit in [API Keys](/keys) or follow the interactive [Quickstart Guide](/quickstart). Then configure your shell environment:

### macOS & Linux (`~/.zshrc` or `~/.bashrc`)

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

Reload your shell and verify:

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

For the current session:

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

To persist across terminals:

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### Project-Scoped `~/.claude/settings.json`

If you prefer keeping gateway settings inside Claude Code's config file:

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## 4 Practical Habits to Cut Claude Code Spend Even Further

1. **Keep Prompt Caching Warm:** Avoid switching models mid-session unless necessary. Reusing the same conversation prefix lets Anthropic prompt caching slash repeated input token costs by up to 90%.
2. **Compact Long Threads Early:** Use `/compact` or start a fresh session when moving to an unrelated feature so stale diffs are not resent on every turn.
3. **Set Per-Key USD Spend Caps:** Create separate keys for daily coding, CI experiments, and side projects in [API Keys](/keys), each with its own hard USD cap so a stuck agent loop can never drain your balance.
4. **Compare Model Tiers Before Big Runs:** Use the [Model Plaza](/model-plaza) pricing table and test prompt quality in the [Playground](/playground) before launching large batch refactors.

---

## Frequently Asked Questions

### Does prompt caching still work through the gateway?
Yes. Anthropic `cache_control` headers and cache read/creation accounting pass straight through, so you receive both prompt caching reductions and gateway group discounts.

### How is usage billed?
All balances and request logs are denominated 1:1 in USD, and you can top up anytime via card or USDT in [Billing & Top-Up](/purchase).

### Is my source code stored or used for training?
No. The gateway operates under a strict Zero Data Retention architecture—prompts and code completions are streamed through and never persisted. Read full details in our [Privacy & Zero Data Retention Policy](/privacy).
$p1_en_m$,
        1,
        'published',
        'en',
        NOW()
    )
    ON CONFLICT (slug) DO NOTHING
    RETURNING id, slug, title, description, markdown, revision, locale, updated_at
),
inserted_pub AS (
    INSERT INTO blog_publications (post_id, slug, title, description, markdown, revision, locale, published_at)
    SELECT id, slug, title, description, markdown, revision, locale, updated_at
    FROM inserted_post
    ON CONFLICT DO NOTHING
    RETURNING post_id
),
inserted_tr AS (
    INSERT INTO blog_translations (post_id, locale, slug, source_hash, title, description, markdown, image_ids, state, last_error, attempts)
    SELECT p.id, v.locale, v.slug, v.source_hash, v.title, v.description, v.markdown, '{}'::uuid[], 'ready', '', 0
    FROM inserted_post p
    JOIN (VALUES
        ('ja', 'reduce-claude-code-api-cost-guide-ja', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_ja_t$Claude Code APIを安く使う方法：設定変更3分でコストを50%以上削減$p1_ja_t$, $p1_ja_d$Claude Code APIの料金を50%以上節約する実践ガイド。ANTHROPIC_BASE_URLの設定、プロンプトキャッシュ活用、キー別USD上限設定をmacOS・Linux・Windows向けに解説。$p1_ja_d$, $p1_ja_m$## 結論（Answer First）

**`ANTHROPIC_BASE_URL` と `ANTHROPIC_AUTH_TOKEN` を Anthropic 互換の統合ゲートウェイに向けるだけで、普段のワークフローを変えずに Claude Code API を安く使い、料金を 50% 以上削減できます。** プロンプトキャッシュもそのまま維持され、API キーごとの USD 支出上限（Spend Cap）により高額請求も防止できます。

---

## なぜ Claude Code の API 料金は膨らみやすいのか

自律型コーディングエージェントは、1 ターンごとにリポジトリ構造やツール定義、会話履歴をまとめて送信します。大規模なリファクタリングでは短時間で数百万トークンを消費するため、公式定価のまま上限管理なしで運用すると月額コストが想定以上に膨らみます。

## 料金比較：公式 API vs 割引グループ適用ゲートウェイ

最新のモデル別単価と割引倍率は [モデル一覧・料金比較（Model Plaza）](/model-plaza) でリアルタイムに確認できます。

| 利用シーン | 公式 API（定価） | 統合ゲートウェイ（割引グループ） | 主なコスト削減ポイント |
| --- | --- | --- | --- |
| 大規模リファクタリング（Claude Opus / Sonnet） | 100万トークンあたりの定価課金 | 実効コストを最大 40%〜60% 削減 | 入力・出力トークン双方へのグループ割引 |
| 複数ターンのエージェント実行（キャッシュ活用） | 標準キャッシュ読み取り料金 | キャッシュ透過＋グループ割引の併用 | 反復コンテキストのコストを大幅圧縮 |
| 軽微な修正・テスト生成（Claude Haiku） | 高速モデルの定価課金 | 軽量モデル向け割引レート適用 | 定型タスクの単価最適化 |
| 予算超過の防止 | 組織全体のアラート中心 | キー別の日次・累計 USD 支出上限 | エージェントの暴走ループを即時遮断 |

---

## 3分で完了：Claude Code 接続設定

まず [API キー管理](/keys) で支出上限付きの専用キーを発行するか、[クイックスタート](/quickstart) の手順に沿って認証情報を準備してください。

### macOS / Linux（`~/.zshrc` または `~/.bashrc`）

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

設定を反映して動作を確認します：

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

現在のセッションのみ適用する場合：

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

永続的に保存する場合：

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### `~/.claude/settings.json` で設定する方法

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## Claude Code の API 料金をさらに節約する 4 つのコツ

1. **プロンプトキャッシュを維持する：** セッション途中で不要にモデルを切り替えないことで、キャッシュヒット時の入力トークン単価を最大 90% 削減できます。
2. **タスク切り替え時に履歴を整理する：** 別機能へ移る際は `/compact` または新規セッションを使い、古い差分コンテキストの再送を防ぎます。
3. **キー別に USD 支出上限（Spend Cap）を設定する：** 日常開発用・検証用・CI 用でキーを分け、[API キー管理](/keys) で上限額を指定しておけば安全です。
4. **事前にモデル単価と品質を比較する：** [Model Plaza](/model-plaza) で料金を確認し、[Playground](/playground) で応答品質を試してから本格投入しましょう。

---

## よくある質問（FAQ）

### ゲートウェイ経由でもプロンプトキャッシュは有効ですか？
はい。Anthropic の `cache_control` やキャッシュ読み取り計測はそのまま透過されるため、キャッシュ割引とグループ割引の両方が適用されます。

### 課金通貨とチャージ方法は？
すべて 1:1 の透明な USD 建てで管理され、[チャージ・購入ページ](/purchase) からクレジットカードまたは USDT で即時残高追加できます。

### ソースコードが保存されたり学習に使われたりしませんか？
一切ありません。ゼロデータ保持（ZDR）設計によりプロンプトと応答は保存されません。詳細は [プライバシーポリシー](/privacy) をご確認ください。
$p1_ja_m$),
        ('de', 'reduce-claude-code-api-cost-guide-de', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_de_t$Claude API günstig nutzen: Claude Code Kosten um über 50 % senken$p1_de_t$, $p1_de_d$Senken Sie Ihre Claude Code API-Kosten um über 50 % mit kompatiblem Gateway, Prompt-Caching und USD-Ausgabenlimits pro Schlüssel für macOS, Linux und Windows.$p1_de_d$, $p1_de_m$## Kurzantwort

**Sie können die Claude Code API günstig nutzen und Ihre laufenden Kosten in unter drei Minuten um über 50 % senken, indem Sie `ANTHROPIC_BASE_URL` und `ANTHROPIC_AUTH_TOKEN` auf ein Anthropic-kompatibles Gateway mit Gruppenrabatten und vollem Prompt-Caching umstellen.** Alle CLI-Befehle, Tool-Aufrufe und IDE-Workflows bleiben unverändert, während harte USD-Ausgabenlimits pro API-Schlüssel vor unerwarteten Rechnungen schützen.

---

## Warum Claude Code API-Kosten schnell steigen

Agentische Coding-Workflows senden bei jedem Schritt Projektkontext, Tool-Definitionen und den gesamten Gesprächsverlauf. Ohne rabattierte Token-Preise, Caching-Transparenz und feste Ausgabenlimits summieren sich komplexe Refactorings rasch zu hohen monatlichen Ausgaben.

## Kostenvergleich: Offizielle API vs. Einheitliches Gateway

Aktuelle Modellpreise und Rabattfaktoren finden Sie jederzeit live im [Model Plaza](/model-plaza):

| Anwendungsfall | Offizielle Listenpreise | Gateway mit Gruppenrabatt | Wichtigster Spareffekt |
| --- | --- | --- | --- |
| Großes Refactoring (Claude Opus / Sonnet) | Voller Listenpreis je 1 Mio. Token | Bis zu 40 %–60 % geringerer Faktor | Rabatt auf Input- und Output-Token |
| Mehrstufige Agent-Schleifen (Cache) | Reguläre Cache-Lesekosten | Volles Caching + Gruppenrabatt | Kumulierte Ersparnis bei Kontext-Wiederholung |
| Kleine Fixes & Tests (Claude Haiku) | Reguläre Fast-Model-Preise | Vergünstigte Gruppen-Tarife | Günstiges Routing für Routineaufgaben |
| Kostenschutz bei Endlosschleifen | Nur globale Abrechnungswarnungen | Harte USD-Limits pro API-Schlüssel | Sofortiger Stopp bei Budgetgrenze |

---

## Einrichtung in 3 Minuten für Claude Code

Erstellen Sie zuerst einen API-Schlüssel mit festem USD-Limit unter [API-Schlüssel](/keys) oder folgen Sie dem [Quickstart-Guide](/quickstart).

### macOS & Linux (`~/.zshrc` oder `~/.bashrc`)

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

Konfiguration laden und prüfen:

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

Für die aktuelle Sitzung:

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

Dauerhaft für Ihren Benutzer speichern:

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### Konfiguration über `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## 4 Praxistipps zum weiteren Sparen

1. **Prompt-Caching aktiv nutzen:** Vermeiden Sie unnötige Modellwechsel innerhalb derselben Aufgabe, damit wiederholte Eingabe-Token bis zu 90 % günstiger berechnet werden.
2. **Lange Sitzungen regelmäßig kürzen:** Nutzen Sie `/compact` oder starten Sie für neue Features eine frische Sitzung.
3. **Separate Schlüssel mit USD-Budget anlegen:** Trennen Sie Alltag, CI und Experimente über [API-Schlüssel](/keys) mit individuellen Spend Caps.
4. **Modelle vorab vergleichen:** Prüfen Sie Preise im [Model Plaza](/model-plaza) und testen Sie Prompts im [Playground](/playground).

---

## Häufig gestellte Fragen (FAQ)

### Funktioniert Anthropic Prompt-Caching über das Gateway weiterhin?
Ja. Sämtliche `cache_control`-Header und Cache-Metriken werden unverändert durchgereicht, sodass Cache-Rabatt und Gruppenrabatt zusammenwirken.

### Wie erfolgt die Abrechnung?
Transparent 1:1 in USD. Guthaben lässt sich jederzeit per Karte oder USDT unter [Guthaben aufladen](/purchase) buchen.

### Wird mein Quellcode gespeichert oder für KI-Training genutzt?
Nein. Dank strikter Zero-Data-Retention-Architektur werden Prompts und Antworten niemals gespeichert. Details stehen in der [Datenschutzerklärung](/privacy).
$p1_de_m$),
        ('fr', 'reduce-claude-code-api-cost-guide-fr', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_fr_t$API Claude moins cher : réduire vos coûts Claude Code de plus de 50 %$p1_fr_t$, $p1_fr_d$Utilisez l'API Claude moins cher dans Claude Code grâce à une passerelle compatible Anthropic, au prompt caching et aux plafonds USD par clé sur macOS, Linux et Windows.$p1_fr_d$, $p1_fr_m$## Réponse rapide

**Vous pouvez obtenir une API Claude moins cher et réduire vos coûts Claude Code de plus de 50 % en trois minutes en pointant `ANTHROPIC_BASE_URL` et `ANTHROPIC_AUTH_TOKEN` vers une passerelle compatible Anthropic à tarifs de groupe.** Votre workflow CLI, vos outils et le prompt caching restent identiques, avec en plus des plafonds de dépenses USD stricts par clé.

---

## Pourquoi les factures Claude Code grimpent vite

Les boucles d'agents de développement renvoient à chaque tour l'historique de session, les schémas d'outils et les extraits du dépôt. Sans remise sur les tokens ni plafond par clé, une journée de refactorisation intensive peut rapidement dépasser le budget prévu.

## Comparatif : API officielle vs passerelle unifiée à tarifs de groupe

Consultez les tarifs en direct par modèle dans le [Model Plaza](/model-plaza) :

| Profil d'usage | Tarifs officiels publics | Passerelle avec tarif de groupe | Levier d'économie principal |
| --- | --- | --- | --- |
| Refactorisation complexe (Claude Opus / Sonnet) | Prix catalogue par million de tokens | Jusqu'à 40 %–60 % de réduction effective | Multiplicateur réduit en entrée et sortie |
| Boucles multi-tours avec cache | Frais standard de lecture du cache | Prompt caching intégral + remise de groupe | Économies cumulées sur le contexte répété |
| Corrections rapides & tests (Claude Haiku) | Tarif standard modèle rapide | Tarif de groupe optimisé | Routage économique pour les sous-tâches |
| Protection contre les dérives | Alertes globales uniquement | Plafonds USD stricts par clé API | Coupure immédiate avant dépassement |

---

## Configuration en 3 minutes pour Claude Code

Générez d'abord une clé dédiée avec plafond de dépenses dans [Clés API](/keys) ou suivez le [Guide de démarrage rapide](/quickstart).

### macOS & Linux (`~/.zshrc` ou `~/.bashrc`)

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

Rechargez votre terminal et vérifiez :

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

Pour la session en cours :

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

Pour enregistrer la configuration de façon permanente :

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### Fichier `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## 4 réflexes pour économiser encore davantage

1. **Conservez le prompt caching actif :** Évitez de changer de modèle au milieu d'une session afin de profiter jusqu'à 90 % de remise sur le contexte réutilisé.
2. **Compactez les longs échanges :** Lancez `/compact` ou ouvrez une nouvelle session pour chaque nouvelle fonctionnalité.
3. **Isolez vos clés par usage :** Définissez des plafonds USD distincts dans [Clés API](/keys) pour le quotidien, la CI et les prototypes.
4. **Comparez avant de lancer un lot :** Vérifiez les coûts dans [Model Plaza](/model-plaza) et testez vos prompts dans le [Playground](/playground).

---

## Foire aux questions (FAQ)

### Le prompt caching Anthropic fonctionne-t-il toujours ?
Oui. Les en-têtes `cache_control` et la comptabilisation du cache sont transmis sans altération, cumulant remise de cache et remise de groupe.

### Comment fonctionne la facturation ?
Les soldes sont gérés en USD 1:1 transparent, rechargeables par carte ou USDT dans [Recharge & Facturation](/purchase).

### Mon code source est-il conservé ou utilisé pour l'entraînement ?
Non. L'architecture Zero Data Retention garantit qu'aucun prompt ni code n'est stocké. Plus de détails sur notre page [Confidentialité](/privacy).
$p1_fr_m$),
        ('es', 'reduce-claude-code-api-cost-guide-es', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_es_t$Cómo reducir el costo de la API de Claude Code más de un 50 %$p1_es_t$, $p1_es_d$Ahorra más de un 50 % en la API de Claude Code con una pasarela compatible con Anthropic, caché de prompts y límites de gasto USD por clave en macOS, Linux y Windows.$p1_es_d$, $p1_es_m$## Respuesta rápida

**Puedes reducir el costo de la API de Claude Code en más de un 50 % en menos de tres minutos configurando `ANTHROPIC_BASE_URL` y `ANTHROPIC_AUTH_TOKEN` hacia una pasarela compatible con Anthropic con tarifas de grupo y caché de prompts.** Mantienes el mismo flujo en terminal y sumas límites estrictos de gasto en USD por clave.

---

## Por qué suben rápido las facturas de Claude Code

Los agentes de programación envían contexto del repositorio, definiciones de herramientas e historial en cada turno. En sesiones largas de refactorización se consumen millones de tokens, por lo que pagar tarifa oficial sin topes de gasto eleva el costo mensual sin aviso.

## Comparativa de costos: API oficial vs. pasarela unificada

Consulta los precios actualizados por modelo en el [Model Plaza](/model-plaza):

| Escenario de uso | Tarifa oficial | Pasarela con tarifa de grupo | Ventaja principal |
| --- | --- | --- | --- |
| Refactorización profunda (Claude Opus / Sonnet) | Precio de lista por millón de tokens | Hasta 40 %–60 % menos en costo efectivo | Descuento de grupo en entrada y salida |
| Bucles multi-turno con caché | Tarifa estándar de lectura de caché | Caché completo + descuento de grupo | Ahorro compuesto en contexto repetido |
| Correcciones rápidas y tests (Claude Haiku) | Tarifa estándar de modelo rápido | Tarifa reducida de grupo | Menor costo en tareas rutinarias |
| Control de presupuesto | Solo alertas generales de cuenta | Límites USD estrictos por clave API | Corte automático ante bucles infinitos |

---

## Configuración en 3 minutos para Claude Code

Primero crea una clave con tope de gasto en [Claves API](/keys) o revisa la [Guía rápida](/quickstart).

### macOS y Linux (`~/.zshrc` o `~/.bashrc`)

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

Recarga tu shell y comprueba la versión:

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

Para la sesión actual:

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

De forma permanente para tu usuario:

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### Configuración en `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## 4 hábitos prácticos para ahorrar aún más

1. **Aprovecha el caché de prompts:** Evita cambiar de modelo a mitad de sesión para ahorrar hasta un 90 % en tokens repetidos.
2. **Compacta conversaciones largas:** Usa `/compact` o inicia una sesión nueva al pasar a otra funcionalidad.
3. **Separa claves por entorno:** Asigna topes USD independientes en [Claves API](/keys) para desarrollo diario, pruebas y CI.
4. **Compara modelos antes de tareas masivas:** Revisa tarifas en [Model Plaza](/model-plaza) y prueba respuestas en el [Playground](/playground).

---

## Preguntas frecuentes (FAQ)

### ¿Sigue funcionando el prompt caching de Anthropic?
Sí. Los encabezados `cache_control` y la contabilidad de caché pasan intactos, combinando el ahorro de caché con el descuento de grupo.

### ¿Cómo se factura el consumo?
Con saldo transparente 1:1 en USD, recargable con tarjeta o USDT desde [Recargas y Facturación](/purchase).

### ¿Se almacena mi código fuente o se usa para entrenar modelos?
No. Operamos con arquitectura Zero Data Retention: tus prompts y respuestas nunca se guardan. Consulta nuestra [Política de Privacidad](/privacy).
$p1_es_m$),
        ('ko', 'reduce-claude-code-api-cost-guide-ko', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_ko_t$Claude API 저렴하게 쓰는 법: Claude Code 비용 50% 이상 절감 가이드$p1_ko_t$, $p1_ko_d$Anthropic 호환 게이트웨이, 프롬프트 캐싱, 키별 USD 지출 한도로 Claude Code API 비용을 50% 이상 줄이는 방법을 macOS·Linux·Windows 설정과 함께 안내합니다.$p1_ko_d$, $p1_ko_m$## 핵심 요약

**`ANTHROPIC_BASE_URL`과 `ANTHROPIC_AUTH_TOKEN`을 Anthropic 호환 통합 게이트웨이로 지정하면 단 3분 만에 워크플로우 변경 없이 Claude API를 저렴하게 사용하고 Claude Code 비용을 50% 이상 절감할 수 있습니다.** 프롬프트 캐싱이 그대로 유지되며, 키별 USD 지출 한도로 예기치 않은 과금도 차단합니다.

---

## Claude Code API 비용이 빠르게 늘어나는 이유

에이전트형 코딩 도구는 매 턴마다 저장소 컨텍스트, 도구 스키마, 누적 대화 기록을 함께 전송합니다. 대규모 리팩터링에서는 수백만 토큰이 순식간에 소비되므로 공식 정가와 무제한 키 조합은 비용 예측을 어렵게 만듭니다.

## 비용 비교: 공식 API vs 할인 그룹 통합 게이트웨이

실시간 모델별 단가와 할인 배율은 [Model Plaza](/model-plaza)에서 바로 확인할 수 있습니다.

| 작업 유형 | 공식 API 정가 기준 | 통합 게이트웨이 (그룹 할인) | 핵심 절감 요인 |
| --- | --- | --- | --- |
| 대규모 리팩터링 (Claude Opus / Sonnet) | 100만 토큰당 공식 정가 | 실질 단가 최대 40%~60% 절감 | 입력·출력 토큰 그룹 할인 적용 |
| 다중 턴 에이전트 루프 (캐시 활용) | 기본 캐시 읽기 요금 | 프롬프트 캐시 패스스루 + 그룹 할인 | 반복 컨텍스트 비용 중복 절감 |
| 간단한 수정 및 테스트 (Claude Haiku) | 고속 모델 공식 단가 | 경량 티어 할인 요율 | 반복 서브태스크 단가 최적화 |
| 초과 과금 방지 | 계정 단위 알림 중심 | API 키별 일일·누적 USD 한도 | 무한 루프 발생 시 즉시 차단 |

---

## 3분 완성: Claude Code 연결 설정

먼저 [API 키 관리](/keys)에서 지출 한도가 설정된 전용 키를 발급하거나 [빠른 시작 가이드](/quickstart)를 참고하세요.

### macOS / Linux (`~/.zshrc` 또는 `~/.bashrc`)

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

설정을 반영하고 버전을 확인합니다:

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

현재 터미널 세션에 적용:

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

영구 환경 변수로 저장:

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### `~/.claude/settings.json` 파일 설정

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## Claude Code 비용을 더 줄이는 4가지 습관

1. **프롬프트 캐시 유지하기:** 작업 도중 불필요하게 모델을 바꾸지 않으면 반복 입력 토큰 비용을 최대 90%까지 줄일 수 있습니다.
2. **긴 대화 조기 압축:** 다른 기능으로 넘어갈 때는 `/compact`를 쓰거나 새 세션을 시작하세요.
3. **용도별 키 분리 및 USD 상한 지정:** 일상 개발, CI, 실험용 키를 [API 키 관리](/keys)에서 분리하고 각각의 한도를 설정하세요.
4. **대규모 작업 전 단가 비교:** [Model Plaza](/model-plaza)에서 모델 요율을 확인하고 [Playground](/playground)에서 품질을 미리 검증하세요.

---

## 자주 묻는 질문 (FAQ)

### 게이트웨이를 통해도 프롬프트 캐싱이 정상 동작하나요?
네. Anthropic `cache_control` 헤더와 캐시 읽기/생성 과금이 그대로 전달되어 캐시 할인과 그룹 할인을 동시에 누릴 수 있습니다.

### 결제는 어떤 통화로 이루어지나요?
모든 잔액과 사용 로그는 1:1 USD 기준으로 투명하게 정산되며, [충전 및 결제](/purchase)에서 카드 또는 USDT로 충전할 수 있습니다.

### 소스 코드가 저장되거나 모델 학습에 사용되나요?
아니요. 엄격한 제로 데이터 보존(ZDR) 아키텍처로 프롬프트와 응답을 저장하지 않습니다. 자세한 내용은 [개인정보 처리방침](/privacy)을 확인하세요.
$p1_ko_m$),
        ('pt-BR', 'reduce-claude-code-api-cost-guide-pt-br', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_pt_br_t$Como economizar mais de 50% na API do Claude Code sem mudar seu fluxo$p1_pt_br_t$, $p1_pt_br_d$Reduza em mais de 50% o custo da API do Claude Code com gateway compatível com Anthropic, prompt caching e limite de gastos em USD por chave no macOS, Linux e Windows.$p1_pt_br_d$, $p1_pt_br_m$## Resposta rápida

**Você pode economizar mais de 50% na API do Claude Code em menos de três minutos apontando `ANTHROPIC_BASE_URL` e `ANTHROPIC_AUTH_TOKEN` para um gateway compatível com Anthropic com tarifas de grupo e prompt caching completo.** O CLI, os comandos e a rotina na IDE continuam idênticos, agora com limites rígidos em USD por chave.

---

## Por que os gastos do Claude Code crescem rápido

Agentes de programação enviam contexto do repositório, definições de ferramentas e histórico em cada turno. Em sessões longas de refatoração, milhões de tokens são processados rapidamente, tornando o preço de tabela sem limite por chave um risco para o orçamento.

## Comparativo de custos: API oficial vs. gateway unificado

Veja os multiplicadores atualizados por modelo no [Model Plaza](/model-plaza):

| Cenário de uso | Preço oficial de tabela | Gateway com tarifa de grupo | Principal economia |
| --- | --- | --- | --- |
| Refatoração pesada (Claude Opus / Sonnet) | Preço cheio por 1M de tokens | Até 40%–60% menor no custo efetivo | Desconto de grupo em entrada e saída |
| Loops multi-turno com cache | Tarifa padrão de leitura de cache | Prompt caching integral + desconto | Economia composta em contexto repetido |
| Ajustes rápidos e testes (Claude Haiku) | Tarifa cheia de modelo rápido | Tarifa reduzida de grupo | Menor custo em subtarefas rotineiras |
| Proteção contra estouro | Apenas alertas globais | Limites rígidos em USD por chave | Corte automático contra loops presos |

---

## Configuração em 3 minutos para o Claude Code

Primeiro gere uma chave com limite de gasto em [Chaves de API](/keys) ou siga o [Guia Rápido](/quickstart).

### macOS e Linux (`~/.zshrc` ou `~/.bashrc`)

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

Recarregue o terminal e valide:

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

Para a sessão atual:

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

Para salvar permanentemente:

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### Arquivo `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## 4 práticas para reduzir ainda mais sua fatura

1. **Mantenha o prompt caching aquecido:** Evite alternar modelos no meio da tarefa para economizar até 90% nos tokens repetidos.
2. **Compacte sessões longas cedo:** Use `/compact` ou abra uma nova sessão ao trocar de funcionalidade.
3. **Crie chaves separadas com teto em USD:** Divida uso diário, CI e testes em [Chaves de API](/keys) com limites independentes.
4. **Compare modelos antes de grandes rodadas:** Consulte preços no [Model Plaza](/model-plaza) e valide prompts no [Playground](/playground).

---

## Perguntas frequentes (FAQ)

### O prompt caching da Anthropic continua funcionando?
Sim. Os cabeçalhos `cache_control` e a contabilização de cache passam integralmente, somando desconto de cache com desconto de grupo.

### Como funciona a cobrança?
O saldo é 1:1 transparente em USD, com recarga via cartão ou USDT em [Recarga e Cobrança](/purchase).

### Meu código-fonte é armazenado ou usado em treinamento?
Não. Seguimos arquitetura Zero Data Retention: prompts e respostas nunca ficam gravados. Confira nossa [Política de Privacidade](/privacy).
$p1_pt_br_m$),
        ('zh', 'reduce-claude-code-api-cost-guide-zh', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_zh_t$Claude Code API 降本指南：3 分钟配置立省 50%+ 费用$p1_zh_t$, $p1_zh_d$通过 Anthropic 兼容统一网关、Prompt Caching 与单 Key USD 预算上限，将 Claude Code API 成本降低 50% 以上，含 macOS、Linux 与 Windows 配置步骤。$p1_zh_d$, $p1_zh_m$## 核心结论

**只需将 `ANTHROPIC_BASE_URL` 和 `ANTHROPIC_AUTH_TOKEN` 指向支持分组折扣与完整 Prompt Caching 的 Anthropic 兼容网关，3 分钟即可把 Claude Code API 费用降低 50% 以上，且无需改变任何日常开发工作流。** 同时可为每个 API Key 设置硬性 USD 消费上限，避免 Agent 异常循环导致超支。

---

## 为什么 Claude Code 账单容易飙升

Agent 编码工作流会在每轮对话中重复发送仓库上下文、工具定义和历史记录。单次大型重构就能消耗数百万输入 Token，如果直接按官方原价计费且缺乏单 Key 限额，月度账单很难可控。

## 成本对比：官方直连 API vs 折扣分组统一网关

实时模型单价与折扣倍率可随时在 [模型广场（Model Plaza）](/model-plaza) 查看：

| 使用场景 | 官方直连原价 | 统一网关（分组折扣） | 核心省钱机制 |
| --- | --- | --- | --- |
| 大型代码重构（Claude Opus / Sonnet） | 按官方每百万 Token 标价计费 | 实际单价降低 40%–60% | 输入与输出 Token 均享分组倍率折扣 |
| 多轮 Agent 循环（开启缓存） | 标准 Prompt Cache 读取费用 | 完整透传缓存 + 叠加分组折扣 | 重复上下文成本双重压缩 |
| 日常小改与单测生成（Claude Haiku） | 轻量模型官方原价 | 轻量模型专属折扣分组 | 常规子任务低成本路由 |
| 防失控预算保护 | 仅支持组织级告警 | 单 Key 每日/累计 USD 硬上限 | 触及上限立即熔断防暴走 |

---

## 3 分钟无痛接入 Claude Code

先在 [API 密钥管理](/keys) 创建一个带 USD 上限的专用 Key，或参考 [快速开始指南](/quickstart) 完成准备。

### macOS 与 Linux（`~/.zshrc` 或 `~/.bashrc`）

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

刷新配置并验证：

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

当前会话临时生效：

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

持久化到用户环境变量：

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### 写入 `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## 进一步降低 Claude Code 费用的 4 个实用技巧

1. **保持 Prompt Caching 命中：** 同一任务内避免频繁切换模型，重复上下文输入费用最高可省 90%。
2. **及时压缩长对话：** 切换新功能开发前执行 `/compact` 或开启新会话，避免携带陈旧 Diff。
3. **按场景拆分 API Key 与限额：** 在 [API 密钥管理](/keys) 中区分日常开发、CI 和实验用途，分别设置 USD 上限。
4. **先对比再批量执行：** 在 [模型广场](/model-plaza) 对比模型费率，并在 [在线调试台（Playground）](/playground) 验证输出效果。

---

## 常见问题（FAQ）

### 通过网关调用还能享受 Prompt Caching 吗？
可以。Anthropic 的 `cache_control` 标记与缓存读写计费会完整透传，缓存折扣与网关分组折扣可叠加生效。

### 余额如何计费与充值？
所有余额与明细严格按 1:1 USD 透明计价，可在 [充值与账单](/purchase) 使用银行卡或 USDT 随时充值。

### 源码会被记录或用于模型训练吗？
不会。平台采用零数据保留（ZDR）架构，请求内容与代码响应均不落盘，详情见 [隐私与零数据保留政策](/privacy)。
$p1_zh_m$),
        ('zh-TW', 'reduce-claude-code-api-cost-guide-zh-tw', '77768050dc9fcdff13372086fae7cb316e6f32aea13f49660290e81cddc76e3e', $p1_zh_tw_t$Claude Code API 省錢指南：3 分鐘設定立省 50%+ 費用$p1_zh_tw_t$, $p1_zh_tw_d$透過 Anthropic 相容統一閘道、Prompt Caching 與單一金鑰 USD 預算上限，將 Claude Code API 費用降低 50% 以上，附 macOS、Linux 與 Windows 設定教學。$p1_zh_tw_d$, $p1_zh_tw_m$## 核心結論

**只要將 `ANTHROPIC_BASE_URL` 與 `ANTHROPIC_AUTH_TOKEN` 指向支援分組折扣與完整 Prompt Caching 的 Anthropic 相容閘道，3 分鐘內即可將 Claude Code API 成本降低 50% 以上，且不需改變任何既有開發流程。** 同時可為每組 API 金鑰設定硬性 USD 消費上限，防止 Agent 迴圈失控造成超支。

---

## 為什麼 Claude Code 帳單容易快速膨脹

Agent 編碼流程會在每輪對話中反覆送出專案上下文、工具定義與歷史紀錄。單次大型重構就可能消耗數百萬輸入 Token，若直接以官方定價計費又缺少單鑰上限，月度支出往往難以掌握。

## 費用比較：官方直連 API vs 折扣分組統一閘道

即時模型費率與折扣倍率可隨時前往 [模型廣場（Model Plaza）](/model-plaza) 查詢：

| 使用情境 | 官方直連原價 | 統一閘道（分組折扣） | 主要省費機制 |
| --- | --- | --- | --- |
| 大型程式碼重構（Claude Opus / Sonnet） | 官方每百萬 Token 標價 | 實質單價降低 40%–60% | 輸入與輸出 Token 皆享分組折扣 |
| 多輪 Agent 迴圈（啟用快取） | 標準 Prompt Cache 讀取費 | 完整透傳快取 + 疊加分組折扣 | 重複上下文費用雙重壓縮 |
| 日常小修與單元測試（Claude Haiku） | 輕量模型官方原價 | 輕量模型專屬折扣分組 | 常規子任務低成本路由 |
| 防失控預算保護 | 僅有組織層級警示 | 單鑰每日／累計 USD 硬上限 | 達標即刻截斷防止暴衝 |

---

## 3 分鐘快速串接 Claude Code

先在 [API 金鑰管理](/keys) 建立附帶 USD 上限的專用金鑰，或參考 [快速開始指南](/quickstart) 完成前置作業。

### macOS 與 Linux（`~/.zshrc` 或 `~/.bashrc`）

```bash
export ANTHROPIC_BASE_URL="https://your-gateway-domain"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
```

重新載入設定並驗證：

```bash
source ~/.zshrc
claude --version
```

### Windows PowerShell

僅套用於目前視窗：

```powershell
$env:ANTHROPIC_BASE_URL = "https://your-gateway-domain"
$env:ANTHROPIC_AUTH_TOKEN = "sk-your-api-key"
```

永久寫入使用者環境變數：

```powershell
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://your-gateway-domain", "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", "sk-your-api-key", "User")
```

### 寫入 `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://your-gateway-domain",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-api-key"
  }
}
```

---

## 進一步壓低 Claude Code 費用的 4 個技巧

1. **維持 Prompt Caching 命中：** 同一任務中避免隨意切換模型，重複上下文輸入費最高可省 90%。
2. **及早壓縮長對話：** 切換新功能時使用 `/compact` 或另開新會話，避免重複傳送過時 Diff。
3. **依情境拆分金鑰與上限：** 在 [API 金鑰管理](/keys) 為日常開發、CI 與測試分別設定獨立 USD 上限。
4. **先比較再大量執行：** 先到 [模型廣場](/model-plaza) 比對費率，並在 [Playground](/playground) 驗證輸出品質。

---

## 常見問題（FAQ）

### 經由閘道呼叫仍支援 Prompt Caching 嗎？
支援。Anthropic 的 `cache_control` 標頭與快取讀寫計費會完整透傳，快取折扣可與分組折扣同時生效。

### 餘額如何計價與儲值？
所有餘額與紀錄皆採 1:1 USD 透明計價，可於 [儲值與帳單](/purchase) 使用信用卡或 USDT 即時儲值。

### 原始碼會被儲存或用於模型訓練嗎？
不會。平台採行零資料保留（ZDR）架構，提示詞與程式碼輸出皆不留存，詳情請見 [隱私與零資料保留政策](/privacy)。
$p1_zh_tw_m$)
    ) AS v(locale, slug, source_hash, title, description, markdown) ON TRUE
    ON CONFLICT DO NOTHING
    RETURNING post_id, locale, slug, title, description, markdown, image_ids
)
INSERT INTO blog_translation_publications (post_id, locale, slug, title, description, markdown, image_ids)
SELECT t.post_id, t.locale, t.slug, t.title, t.description, t.markdown, t.image_ids
FROM inserted_tr t
JOIN inserted_pub pub ON pub.post_id = t.post_id
ON CONFLICT DO NOTHING;

-- Article 2: cursor-cline-codex-cli-unified-api-setup
WITH inserted_post AS (
    INSERT INTO blog_posts (slug, title, description, markdown, revision, status, locale, updated_at)
    VALUES (
        'cursor-cline-codex-cli-unified-api-setup',
        $p2_en_t$Unified API Setup Guide for Cursor, Cline, Roo Code, Codex CLI & OpenCode$p2_en_t$,
        $p2_en_d$Connect Cursor, Cline, Roo Code, Codex CLI, OpenCode, and OpenAI or Anthropic SDKs to one gateway endpoint with per-key USD spend caps against runaway agent loops.$p2_en_d$,
        $p2_en_m$## Quick Answer

**You can connect Cursor, Cline, Roo Code, Codex CLI, OpenCode, and both OpenAI and Anthropic SDKs to a single unified API gateway in minutes—using one USD balance pool and isolated per-tool API keys with hard spend caps.** No code rewrites are required; simply override the base URL and paste your scoped key.

---

## Tool Compatibility Matrix

Every major AI coding tool and SDK connects through standard OpenAI, Anthropic, or Gemini protocols:

| Tool / SDK | Protocol | Base URL Format | Auth Header / Env Var | Per-Key USD Spend Cap |
| --- | --- | --- | --- | --- |
| **Cursor** | OpenAI Compatible | `https://your-gateway-domain/v1` | Custom API Key in Settings | Supported |
| **Cline / Roo Code** | OpenAI or Anthropic | `https://your-gateway-domain/v1` (or root for Anthropic) | Provider API Key | Supported |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Supported |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | Provider `apiKey` | Supported |
| **OpenAI Python / TS SDK** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Supported |
| **Anthropic Python / TS SDK** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | Supported |

Browse supported model IDs in the [Model Plaza](/model-plaza) or verify connectivity immediately in the [Playground](/playground).

---

## Exact Drop-In Configuration Snippets

### 1. Cursor IDE

1. Open **Cursor Settings → Models**.
2. Enable **Override OpenAI Base URL** and enter `https://your-gateway-domain/v1`.
3. Paste your scoped key from [API Keys](/keys) into **OpenAI API Key**.
4. Add model names listed in the [Model Plaza](/model-plaza) (for example Claude, GPT, or Gemini IDs) and verify.

### 2. Cline & Roo Code (VS Code)

- **API Provider:** Choose `OpenAI Compatible` (for multi-vendor routing) or `Anthropic` (for native Claude caching).
- **Base URL:** `https://your-gateway-domain/v1` (for OpenAI Compatible) or `https://your-gateway-domain` (for Anthropic).
- **API Key:** Paste your tool-specific key from [API Keys](/keys).

### 3. Codex CLI

Add a custom provider to `~/.codex/config.toml` and export your key:

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

Configure a custom provider in `opencode.json`:

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. Official OpenAI & Anthropic SDKs

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## Protecting Against Runaway Agent Loops with Spend Caps

Autonomous coding agents in Cline, Roo Code, and Codex CLI can retry failing builds dozens of times while you step away. Best practice is **one API key per tool**:

1. Create separate keys (`cursor-daily`, `cline-agent`, `codex-cli`) in [API Keys](/keys).
2. Assign a hard daily or total USD Spend Cap to each autonomous agent key.
3. Review per-request token logs and test new prompts safely in the [Playground](/playground) or follow the [Quickstart Guide](/quickstart).

---

## Frequently Asked Questions

### Can I switch between Claude, GPT, and Gemini without changing billing accounts?
Yes. One USD balance in [Billing & Top-Up](/purchase) funds requests across Anthropic, OpenAI, and Gemini models.

### What happens when a key hits its USD Spend Cap?
The gateway immediately rejects further calls on that key with a quota error while leaving your other keys and remaining account balance untouched.
$p2_en_m$,
        1,
        'published',
        'en',
        NOW() - INTERVAL '1 hours'
    )
    ON CONFLICT (slug) DO NOTHING
    RETURNING id, slug, title, description, markdown, revision, locale, updated_at
),
inserted_pub AS (
    INSERT INTO blog_publications (post_id, slug, title, description, markdown, revision, locale, published_at)
    SELECT id, slug, title, description, markdown, revision, locale, updated_at
    FROM inserted_post
    ON CONFLICT DO NOTHING
    RETURNING post_id
),
inserted_tr AS (
    INSERT INTO blog_translations (post_id, locale, slug, source_hash, title, description, markdown, image_ids, state, last_error, attempts)
    SELECT p.id, v.locale, v.slug, v.source_hash, v.title, v.description, v.markdown, '{}'::uuid[], 'ready', '', 0
    FROM inserted_post p
    JOIN (VALUES
        ('ja', 'cursor-cline-codex-cli-unified-api-setup-ja', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_ja_t$Cursor・Cline・Roo Code・Codex CLI・OpenCode 統合API設定ガイド（料金節約＆上限管理）$p2_ja_t$, $p2_ja_d$Cursor APIの料金節約からCline・Roo Code・Codex CLI・OpenCode・公式SDKまで、1つの統合APIゲートウェイとキー別USD上限で安全に運用する設定手順を解説。$p2_ja_d$, $p2_ja_m$## 結論（Answer First）

**Cursor・Cline・Roo Code・Codex CLI・OpenCode、さらに OpenAI / Anthropic 公式 SDK を 1 つの統合 API ゲートウェイへ集約すれば、残高管理を一本化しながら Cursor API の料金節約とエージェント暴走防止を同時に実現できます。** 既存コードの書き換えは不要で、Base URL と専用キーを設定するだけで即日稼働します。

---

## ツール別 互換性マトリクス

主要な AI コーディングツールはすべて標準プロトコルでそのまま接続できます。

| ツール / SDK | プロトコル | Base URL 形式 | 認証設定 | キー別 USD 上限 |
| --- | --- | --- | --- | --- |
| **Cursor** | OpenAI 互換 | `https://your-gateway-domain/v1` | Settings の API Key | 対応 |
| **Cline / Roo Code** | OpenAI または Anthropic | `https://your-gateway-domain/v1`（Anthropic はルート） | プロバイダー API Key | 対応 |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 対応 |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | プロバイダー `apiKey` | 対応 |
| **OpenAI Python / TS SDK** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 対応 |
| **Anthropic Python / TS SDK** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | 対応 |

利用可能なモデル ID は [Model Plaza](/model-plaza) で確認でき、疎通テストは [Playground](/playground) からすぐ実行できます。

---

## コピペで使えるツール別設定例

### 1. Cursor IDE

1. **Cursor Settings → Models** を開きます。
2. **Override OpenAI Base URL** を有効にし、`https://your-gateway-domain/v1` を入力します。
3. [API キー管理](/keys) で発行した Cursor 専用キーを **OpenAI API Key** に貼り付けます。
4. [Model Plaza](/model-plaza) に掲載されている Claude・GPT・Gemini モデル ID を追加して検証します。

### 2. Cline / Roo Code（VS Code）

- **API Provider:** マルチモデル利用なら `OpenAI Compatible`、ネイティブキャッシュ重視なら `Anthropic` を選択。
- **Base URL:** `https://your-gateway-domain/v1`（Anthropic 選択時は `https://your-gateway-domain`）。
- **API Key:** [API キー管理](/keys) の専用キーを入力。

### 3. Codex CLI

`~/.codex/config.toml` にカスタムプロバイダーを追加します：

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

`opencode.json` の設定例：

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. OpenAI / Anthropic 公式 SDK

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## エージェント暴走ループを防ぐキー別 Spend Cap 運用

Cline や Roo Code、Codex CLI はテスト失敗時に自律リトライを繰り返すことがあります。**1 ツール = 1 API キー** の原則で運用すると安全です：

1. [API キー管理](/keys) で `cursor-daily`、`cline-agent`、`codex-cli` と用途別にキーを作成。
2. 自律エージェント用キーには厳格な日次または累計 USD 支出上限を設定。
3. 新モデルの検証は [Playground](/playground) や [クイックスタート](/quickstart) で事前確認。

---

## よくある質問（FAQ）

### Claude・GPT・Gemini を同じ残高で切り替えられますか？
はい。[チャージ・購入ページ](/purchase) の 1 つの USD 残高から全プロバイダーのモデルを利用できます。

### キーの USD 上限に達するとどうなりますか？
そのキーからの追加リクエストのみ即座に拒否され、他のキーやアカウント残高は安全に保護されます。
$p2_ja_m$),
        ('de', 'cursor-cline-codex-cli-unified-api-setup-de', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_de_t$Einheitliche API für Cursor, Cline, Roo Code, Codex CLI & OpenCode einrichten$p2_de_t$, $p2_de_d$Verbinden Sie Cursor, Cline, Roo Code, Codex CLI, OpenCode und OpenAI/Anthropic SDKs mit einem Gateway – OpenAI API Kosten sparen inklusive USD-Limits gegen Agent-Schleifen.$p2_de_d$, $p2_de_m$## Kurzantwort

**Mit einem einzigen einheitlichen API-Gateway verbinden Sie Cursor, Cline, Roo Code, Codex CLI, OpenCode sowie OpenAI- und Anthropic-SDKs in wenigen Minuten – so lassen sich OpenAI API Kosten sparen und gleichzeitig harte USD-Limits pro Tool durchsetzen.** Sie ändern lediglich die Base URL und hinterlegen einen eigenen API-Schlüssel.

---

## Kompatibilitätsmatrix der Entwickler-Tools

Alle gängigen KI-Coding-Tools arbeiten über standardisierte OpenAI- oder Anthropic-Schnittstellen:

| Tool / SDK | Protokoll | Base-URL-Format | Authentifizierung | USD-Limit pro Schlüssel |
| --- | --- | --- | --- | --- |
| **Cursor** | OpenAI-kompatibel | `https://your-gateway-domain/v1` | API-Key in den Einstellungen | Unterstützt |
| **Cline / Roo Code** | OpenAI oder Anthropic | `https://your-gateway-domain/v1` (bzw. Root für Anthropic) | Provider-API-Key | Unterstützt |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Unterstützt |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | Provider `apiKey` | Unterstützt |
| **OpenAI Python / TS SDK** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Unterstützt |
| **Anthropic Python / TS SDK** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | Unterstützt |

Alle verfügbaren Modell-IDs finden Sie im [Model Plaza](/model-plaza), und erste Tests laufen direkt im [Playground](/playground).

---

## Konfigurationsbeispiele zum Kopieren

### 1. Cursor IDE

1. Öffnen Sie **Cursor Settings → Models**.
2. Aktivieren Sie **Override OpenAI Base URL** mit `https://your-gateway-domain/v1`.
3. Hinterlegen Sie Ihren Schlüssel aus [API-Schlüssel](/keys) im Feld **OpenAI API Key**.
4. Fügen Sie gewünschte Claude-, GPT- oder Gemini-IDs aus dem [Model Plaza](/model-plaza) hinzu.

### 2. Cline & Roo Code (VS Code)

- **API Provider:** `OpenAI Compatible` (für alle Anbieter) oder `Anthropic` (für natives Claude-Caching).
- **Base URL:** `https://your-gateway-domain/v1` (oder `https://your-gateway-domain` für Anthropic).
- **API Key:** Dedizierter Schlüssel aus [API-Schlüssel](/keys).

### 3. Codex CLI

Tragen Sie den Provider in `~/.codex/config.toml` ein:

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

Beispiel für `opencode.json`:

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. Offizielle OpenAI- & Anthropic-SDKs

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## Schutz vor Endlosschleifen autonomer Agenten

Autonome Agenten in Cline, Roo Code oder Codex CLI können fehlerhafte Builds dutzendfach wiederholen. Erstellen Sie deshalb **einen eigenen Schlüssel pro Tool** in [API-Schlüssel](/keys) mit einem festen USD-Limit und testen Sie neue Prompts zunächst im [Playground](/playground) oder nach dem [Quickstart-Guide](/quickstart).

---

## Häufig gestellte Fragen (FAQ)

### Reicht ein einziges Guthaben für Claude, GPT und Gemini?
Ja. Ein zentrales USD-Guthaben unter [Guthaben aufladen](/purchase) deckt alle angebundenen Anbieter ab.

### Was passiert beim Erreichen des USD-Limits?
Nur der betroffene Schlüssel wird sofort blockiert; andere Schlüssel und Ihr Restguthaben bleiben unberührt.
$p2_de_m$),
        ('fr', 'cursor-cline-codex-cli-unified-api-setup-fr', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_fr_t$Configurer une API unifiée pour Cursor, Cline, Roo Code, Codex CLI et OpenCode$p2_fr_t$, $p2_fr_d$Connectez Cursor, Cline, Roo Code, Codex CLI, OpenCode et les SDK OpenAI/Anthropic à une seule passerelle API avec plafonds de dépenses USD contre les boucles d'agents.$p2_fr_d$, $p2_fr_m$## Réponse rapide

**Vous pouvez relier Cursor, Cline, Roo Code, Codex CLI, OpenCode ainsi que les SDK OpenAI et Anthropic à une seule passerelle API en quelques minutes, avec un solde USD unique et des plafonds stricts par outil.** Aucune réécriture applicative n'est nécessaire : il suffit de remplacer l'URL de base et la clé API.

---

## Matrice de compatibilité des outils

| Outil / SDK | Protocole | Format d'URL de base | Authentification | Plafond USD par clé |
| --- | --- | --- | --- | --- |
| **Cursor** | Compatible OpenAI | `https://your-gateway-domain/v1` | Clé API dans Settings | Pris en charge |
| **Cline / Roo Code** | OpenAI ou Anthropic | `https://your-gateway-domain/v1` (ou racine Anthropic) | Clé API fournisseur | Pris en charge |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Pris en charge |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | `apiKey` fournisseur | Pris en charge |
| **SDK OpenAI Python / TS** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Pris en charge |
| **SDK Anthropic Python / TS** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | Pris en charge |

Retrouvez la liste des modèles dans [Model Plaza](/model-plaza) et testez vos appels dans le [Playground](/playground).

---

## Exemples de configuration prêts à l'emploi

### 1. Cursor IDE

1. Ouvrez **Cursor Settings → Models**.
2. Activez **Override OpenAI Base URL** avec `https://your-gateway-domain/v1`.
3. Collez votre clé dédiée depuis [Clés API](/keys) dans **OpenAI API Key**.
4. Ajoutez les identifiants Claude, GPT ou Gemini visibles dans [Model Plaza](/model-plaza).

### 2. Cline et Roo Code (VS Code)

- **API Provider :** `OpenAI Compatible` (multi-fournisseurs) ou `Anthropic` (cache natif Claude).
- **Base URL :** `https://your-gateway-domain/v1` (ou `https://your-gateway-domain` pour Anthropic).
- **API Key :** Votre clé dédiée issue de [Clés API](/keys).

### 3. Codex CLI

Ajoutez le fournisseur personnalisé dans `~/.codex/config.toml` :

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

Extrait pour `opencode.json` :

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. SDK officiels OpenAI et Anthropic

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## Sécuriser les boucles d'agents grâce aux plafonds USD

Les agents autonomes peuvent relancer des tests en boucle pendant votre absence. Créez **une clé par outil** dans [Clés API](/keys), assignez-lui un plafond USD strict et consultez le [Guide de démarrage rapide](/quickstart) ou le [Playground](/playground) pour valider vos réglages.

---

## Foire aux questions (FAQ)

### Un seul solde suffit-il pour Claude, GPT et Gemini ?
Oui. Un unique solde USD dans [Recharge & Facturation](/purchase) couvre l'ensemble des modèles.

### Que se passe-t-il si une clé atteint son plafond ?
Seule cette clé est bloquée instantanément ; vos autres clés et le reste du solde demeurent intacts.
$p2_fr_m$),
        ('es', 'cursor-cline-codex-cli-unified-api-setup-es', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_es_t$Guía de API unificada para Cursor, Cline, Roo Code, Codex CLI y OpenCode$p2_es_t$, $p2_es_d$Conecta Cursor, Cline, Roo Code, Codex CLI, OpenCode y los SDK de OpenAI o Anthropic a una sola pasarela con límites de gasto en USD contra bucles de agentes.$p2_es_d$, $p2_es_m$## Respuesta rápida

**Puedes conectar Cursor, Cline, Roo Code, Codex CLI, OpenCode y los SDK oficiales de OpenAI y Anthropic a una sola pasarela API en minutos, usando un único saldo USD y claves aisladas con límite de gasto por herramienta.** Solo cambias la URL base y pegas tu clave.

---

## Matriz de compatibilidad de herramientas

| Herramienta / SDK | Protocolo | Formato de Base URL | Autenticación | Tope USD por clave |
| --- | --- | --- | --- | --- |
| **Cursor** | Compatible con OpenAI | `https://your-gateway-domain/v1` | API Key en Settings | Compatible |
| **Cline / Roo Code** | OpenAI o Anthropic | `https://your-gateway-domain/v1` (o raíz Anthropic) | API Key del proveedor | Compatible |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Compatible |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | `apiKey` del proveedor | Compatible |
| **SDK OpenAI Python / TS** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Compatible |
| **SDK Anthropic Python / TS** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | Compatible |

Consulta los IDs de modelo en [Model Plaza](/model-plaza) y valida las llamadas en el [Playground](/playground).

---

## Configuraciones exactas listas para copiar

### 1. Cursor IDE

1. Abre **Cursor Settings → Models**.
2. Activa **Override OpenAI Base URL** con `https://your-gateway-domain/v1`.
3. Pega tu clave creada en [Claves API](/keys) en **OpenAI API Key**.
4. Agrega los modelos de Claude, GPT o Gemini disponibles en [Model Plaza](/model-plaza).

### 2. Cline y Roo Code (VS Code)

- **API Provider:** Selecciona `OpenAI Compatible` (multi-modelo) o `Anthropic` (caché nativo de Claude).
- **Base URL:** `https://your-gateway-domain/v1` (o `https://your-gateway-domain` para Anthropic).
- **API Key:** Tu clave dedicada desde [Claves API](/keys).

### 3. Codex CLI

Configura `~/.codex/config.toml`:

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

Ejemplo para `opencode.json`:

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. SDK oficiales de OpenAI y Anthropic

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## Seguridad contra bucles infinitos con topes USD

Los agentes autónomos pueden reintentar compilaciones fallidas sin detenerse. Crea **una clave por herramienta** en [Claves API](/keys) con un límite USD estricto, prueba prompts en el [Playground](/playground) y sigue la [Guía rápida](/quickstart).

---

## Preguntas frecuentes (FAQ)

### ¿Un mismo saldo sirve para Claude, GPT y Gemini?
Sí. Un solo saldo USD en [Recargas y Facturación](/purchase) cubre todos los proveedores.

### ¿Qué ocurre cuando una clave alcanza su límite de gasto?
Esa clave deja de aceptar solicitudes de inmediato sin afectar tus otras claves ni el saldo restante.
$p2_es_m$),
        ('ko', 'cursor-cline-codex-cli-unified-api-setup-ko', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_ko_t$Cursor·Cline·Roo Code·Codex CLI·OpenCode 통합 API 설정 및 비용 절감 가이드$p2_ko_t$, $p2_ko_d$Cursor, Cline, Roo Code, Codex CLI, OpenCode 및 OpenAI·Anthropic SDK를 단일 게이트웨이에 연결하고 키별 USD 한도로 에이전트 폭주를 방지하는 방법을 정리했습니다.$p2_ko_d$, $p2_ko_m$## 핵심 요약

**Cursor, Cline, Roo Code, Codex CLI, OpenCode와 공식 OpenAI·Anthropic SDK를 하나의 통합 API 게이트웨이에 연결하면 단일 USD 잔액으로 모든 모델을 사용하면서 도구별 지출 한도까지 완벽하게 제어할 수 있습니다.** 코드 수정 없이 Base URL과 전용 API 키만 입력하면 됩니다.

---

## 주요 개발 도구 호환성 매트릭스

| 도구 / SDK | 프로토콜 | Base URL 형식 | 인증 설정 | 키별 USD 한도 |
| --- | --- | --- | --- | --- |
| **Cursor** | OpenAI 호환 | `https://your-gateway-domain/v1` | Settings API Key | 지원 |
| **Cline / Roo Code** | OpenAI 또는 Anthropic | `https://your-gateway-domain/v1` (Anthropic은 루트) | 공급자 API Key | 지원 |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 지원 |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | 공급자 `apiKey` | 지원 |
| **OpenAI Python / TS SDK** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 지원 |
| **Anthropic Python / TS SDK** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | 지원 |

지원 모델 ID는 [Model Plaza](/model-plaza)에서 확인하고 [Playground](/playground)에서 바로 테스트해 보세요.

---

## 도구별 복사-붙여넣기 설정 예시

### 1. Cursor IDE

1. **Cursor Settings → Models**로 이동합니다.
2. **Override OpenAI Base URL**을 켜고 `https://your-gateway-domain/v1`을 입력합니다.
3. [API 키 관리](/keys)에서 발급한 전용 키를 **OpenAI API Key**에 넣습니다.
4. [Model Plaza](/model-plaza)의 Claude·GPT·Gemini 모델 ID를 추가합니다.

### 2. Cline 및 Roo Code (VS Code)

- **API Provider:** 멀티 모델은 `OpenAI Compatible`, Claude 네이티브 캐싱은 `Anthropic` 선택.
- **Base URL:** `https://your-gateway-domain/v1` (Anthropic은 `https://your-gateway-domain`).
- **API Key:** [API 키 관리](/keys)에서 생성한 도구별 키 입력.

### 3. Codex CLI

`~/.codex/config.toml`에 커스텀 프로바이더를 추가합니다:

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

`opencode.json` 설정 예시:

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. 공식 OpenAI 및 Anthropic SDK

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## 에이전트 무한 루프 방지: 키별 지출 상한 전략

자율 코딩 에이전트는 빌드 오류를 만나면 수십 번 재시도할 수 있습니다. [API 키 관리](/keys)에서 도구마다 별도 키를 만들고 일일/총 USD 한도를 설정하세요. 설정 확인은 [빠른 시작 가이드](/quickstart)와 [Playground](/playground)를 활용하면 편리합니다.

---

## 자주 묻는 질문 (FAQ)

### 하나의 잔액으로 Claude, GPT, Gemini를 모두 쓸 수 있나요?
네. [충전 및 결제](/purchase)의 단일 USD 잔액으로 모든 모델 호출이 정산됩니다.

### 키의 USD 한도에 도달하면 어떻게 되나요?
해당 키의 추가 요청만 즉시 차단되며, 다른 키와 계정 잔액은 안전하게 유지됩니다.
$p2_ko_m$),
        ('pt-BR', 'cursor-cline-codex-cli-unified-api-setup-pt-br', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_pt_br_t$Guia de API unificada para Cursor, Cline, Roo Code, Codex CLI e OpenCode$p2_pt_br_t$, $p2_pt_br_d$Conecte Cursor, Cline, Roo Code, Codex CLI, OpenCode e os SDKs da OpenAI e Anthropic a um único gateway com limites em USD por chave contra loops de agentes.$p2_pt_br_d$, $p2_pt_br_m$## Resposta rápida

**Você pode conectar Cursor, Cline, Roo Code, Codex CLI, OpenCode e os SDKs oficiais da OpenAI e Anthropic a um único gateway de API em minutos, usando um saldo USD unificado e chaves isoladas com teto de gastos.** Basta substituir a Base URL e inserir a chave de cada ferramenta.

---

## Matriz de compatibilidade das ferramentas

| Ferramenta / SDK | Protocolo | Formato de Base URL | Autenticação | Limite USD por chave |
| --- | --- | --- | --- | --- |
| **Cursor** | Compatível com OpenAI | `https://your-gateway-domain/v1` | API Key em Settings | Suportado |
| **Cline / Roo Code** | OpenAI ou Anthropic | `https://your-gateway-domain/v1` (ou raiz Anthropic) | API Key do provedor | Suportado |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Suportado |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | `apiKey` do provedor | Suportado |
| **SDK OpenAI Python / TS** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | Suportado |
| **SDK Anthropic Python / TS** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | Suportado |

Consulte os modelos disponíveis no [Model Plaza](/model-plaza) e valide chamadas no [Playground](/playground).

---

## Configurações prontas para copiar

### 1. Cursor IDE

1. Abra **Cursor Settings → Models**.
2. Ative **Override OpenAI Base URL** com `https://your-gateway-domain/v1`.
3. Cole sua chave dedicada de [Chaves de API](/keys) em **OpenAI API Key**.
4. Adicione os modelos Claude, GPT ou Gemini listados no [Model Plaza](/model-plaza).

### 2. Cline e Roo Code (VS Code)

- **API Provider:** `OpenAI Compatible` (multi-modelo) ou `Anthropic` (cache nativo do Claude).
- **Base URL:** `https://your-gateway-domain/v1` (ou `https://your-gateway-domain` para Anthropic).
- **API Key:** Chave exclusiva criada em [Chaves de API](/keys).

### 3. Codex CLI

Adicione o provedor em `~/.codex/config.toml`:

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

Exemplo em `opencode.json`:

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. SDKs oficiais da OpenAI e Anthropic

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## Proteção contra loops de agentes com limites em USD

Agentes autônomos podem repetir builds com erro várias vezes sem supervisão. Crie **uma chave por ferramenta** em [Chaves de API](/keys) com limite rígido em USD, teste prompts no [Playground](/playground) e consulte o [Guia Rápido](/quickstart).

---

## Perguntas frequentes (FAQ)

### Um único saldo cobre Claude, GPT e Gemini?
Sim. Um único saldo USD em [Recarga e Cobrança](/purchase) atende todos os provedores.

### O que acontece quando a chave atinge o limite?
Apenas aquela chave é bloqueada imediatamente; suas demais chaves e o saldo restante permanecem intactos.
$p2_pt_br_m$),
        ('zh', 'cursor-cline-codex-cli-unified-api-setup-zh', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_zh_t$Cursor、Cline、Roo Code、Codex CLI 与 OpenCode 统一 API 接入指南$p2_zh_t$, $p2_zh_d$一套统一网关接入 Cursor、Cline、Roo Code、Codex CLI、OpenCode 及 OpenAI/Anthropic SDK，附兼容性矩阵、配置片段与单 Key USD 预算熔断实践。$p2_zh_d$, $p2_zh_m$## 核心结论

**只需一个统一 API 网关，几分钟内即可同时接入 Cursor、Cline、Roo Code、Codex CLI、OpenCode 以及 OpenAI/Anthropic 官方 SDK——共用同一 USD 余额池，并为每个工具分配独立 API Key 与硬性预算上限。** 无需改动业务代码，替换 Base URL 与密钥即可直接切换。

---

## 开发工具兼容性矩阵

| 工具 / SDK | 协议标准 | Base URL 格式 | 鉴权方式 | 单 Key USD 限额 |
| --- | --- | --- | --- | --- |
| **Cursor** | OpenAI 兼容 | `https://your-gateway-domain/v1` | Settings 中填写 API Key | 支持 |
| **Cline / Roo Code** | OpenAI 或 Anthropic | `https://your-gateway-domain/v1`（Anthropic 用根地址） | 供应商 API Key | 支持 |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 支持 |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | 供应商 `apiKey` | 支持 |
| **OpenAI Python / TS SDK** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 支持 |
| **Anthropic Python / TS SDK** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | 支持 |

可随时在 [模型广场（Model Plaza）](/model-plaza) 查询模型 ID，或在 [Playground](/playground) 直接测试接口连通性。

---

## 各工具即插即用配置片段

### 1. Cursor IDE

1. 打开 **Cursor Settings → Models**。
2. 勾选 **Override OpenAI Base URL**，填入 `https://your-gateway-domain/v1`。
3. 在 **OpenAI API Key** 填入你在 [API 密钥管理](/keys) 创建的专用 Key。
4. 按需添加 [模型广场](/model-plaza) 中的 Claude、GPT 或 Gemini 模型 ID 并验证。

### 2. Cline 与 Roo Code（VS Code）

- **API Provider：** 多模型路由选择 `OpenAI Compatible`，需要原生 Claude 缓存可选择 `Anthropic`。
- **Base URL：** `https://your-gateway-domain/v1`（选择 Anthropic 时填 `https://your-gateway-domain`）。
- **API Key：** 填入 [API 密钥管理](/keys) 中对应工具的专用密钥。

### 3. Codex CLI

在 `~/.codex/config.toml` 中添加自定义 Provider：

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

在 `opencode.json` 中配置：

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. OpenAI 与 Anthropic 官方 SDK

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## 用单 Key 预算上限防止 Agent 死循环烧钱

Cline、Roo Code、Codex CLI 等自治 Agent 在编译报错时可能自动重试数十次。推荐遵循 **一工具一 Key** 原则：在 [API 密钥管理](/keys) 为每个工具单独建 Key 并设置日/总 USD 上限；新配置可先在 [Playground](/playground) 验证或查看 [快速开始指南](/quickstart)。

---

## 常见问题（FAQ）

### Claude、GPT 和 Gemini 可以共用同一个余额吗？
可以。[充值与账单](/purchase) 中的单一 USD 余额支持全平台所有已接入模型。

### 某个 Key 触及 USD 上限后会怎样？
仅该 Key 的后续请求会被立即拦截，账户其余余额及其他工具 Key 不受任何影响。
$p2_zh_m$),
        ('zh-TW', 'cursor-cline-codex-cli-unified-api-setup-zh-tw', '932cc44f8f77fe0b86841f3630e792d6d9409de3cac6e5ce6cf898c93a1b3191', $p2_zh_tw_t$Cursor、Cline、Roo Code、Codex CLI 與 OpenCode 統一 API 串接指南$p2_zh_tw_t$, $p2_zh_tw_d$單一閘道串接 Cursor、Cline、Roo Code、Codex CLI、OpenCode 與 OpenAI/Anthropic SDK，附相容性矩陣、設定範例與單鑰 USD 預算熔斷建議。$p2_zh_tw_d$, $p2_zh_tw_m$## 核心結論

**透過單一統一 API 閘道，幾分鐘內即可同時串接 Cursor、Cline、Roo Code、Codex CLI、OpenCode 以及 OpenAI／Anthropic 官方 SDK——共用單一 USD 餘額池，並為每個工具配置獨立金鑰與硬性預算上限。** 無需修改程式碼，更換 Base URL 與金鑰即可上線。

---

## 開發工具相容性矩陣

| 工具 / SDK | 協定標準 | Base URL 格式 | 驗證方式 | 單鑰 USD 上限 |
| --- | --- | --- | --- | --- |
| **Cursor** | OpenAI 相容 | `https://your-gateway-domain/v1` | Settings 填入 API Key | 支援 |
| **Cline / Roo Code** | OpenAI 或 Anthropic | `https://your-gateway-domain/v1`（Anthropic 用根網址） | 供應商 API Key | 支援 |
| **Codex CLI** | OpenAI Responses API | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 支援 |
| **OpenCode** | OpenAI / Anthropic | `https://your-gateway-domain/v1` | 供應商 `apiKey` | 支援 |
| **OpenAI Python / TS SDK** | OpenAI Chat / Responses | `https://your-gateway-domain/v1` | `OPENAI_API_KEY` | 支援 |
| **Anthropic Python / TS SDK** | Anthropic Messages | `https://your-gateway-domain` | `ANTHROPIC_API_KEY` | 支援 |

可隨時在 [模型廣場（Model Plaza）](/model-plaza) 查看模型 ID，並在 [Playground](/playground) 立即測試連線。

---

## 各工具即貼即用設定範例

### 1. Cursor IDE

1. 開啟 **Cursor Settings → Models**。
2. 啟用 **Override OpenAI Base URL** 並填入 `https://your-gateway-domain/v1`。
3. 在 **OpenAI API Key** 貼上於 [API 金鑰管理](/keys) 建立的專用金鑰。
4. 新增 [模型廣場](/model-plaza) 中的 Claude、GPT 或 Gemini 模型 ID 並測試。

### 2. Cline 與 Roo Code（VS Code）

- **API Provider：** 多模型切換選 `OpenAI Compatible`，原生 Claude 快取可選 `Anthropic`。
- **Base URL：** `https://your-gateway-domain/v1`（選擇 Anthropic 時填 `https://your-gateway-domain`）。
- **API Key：** 貼上 [API 金鑰管理](/keys) 產生的工具專用金鑰。

### 3. Codex CLI

於 `~/.codex/config.toml` 加入自訂 Provider：

```toml
model_provider = "unified"

[model_providers.unified]
name = "Unified Gateway"
base_url = "https://your-gateway-domain/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"
```

```bash
export OPENAI_API_KEY="sk-your-codex-key"
codex
```

### 4. OpenCode

於 `opencode.json` 設定：

```json
{
  "provider": {
    "unified": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "https://your-gateway-domain/v1",
        "apiKey": "{env:UNIFIED_API_KEY}"
      }
    }
  }
}
```

### 5. OpenAI 與 Anthropic 官方 SDK

```python
from openai import OpenAI

client = OpenAI(
    base_url="https://your-gateway-domain/v1",
    api_key="sk-your-api-key",
)
```

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="https://your-gateway-domain",
    api_key="sk-your-api-key",
)
```

---

## 以單鑰預算上限防範 Agent 無限迴圈

Cline、Roo Code 與 Codex CLI 在測試失敗時可能持續重試。建議採行 **一工具一金鑰** 原則：於 [API 金鑰管理](/keys) 為各工具設定獨立日／總 USD 上限，並搭配 [Playground](/playground) 與 [快速開始指南](/quickstart) 驗證設定。

---

## 常見問題（FAQ）

### Claude、GPT 與 Gemini 可以共用同一個餘額嗎？
可以。[儲值與帳單](/purchase) 中的單一 USD 餘額即可支付所有模型呼叫。

### 單一金鑰達到 USD 上限時會發生什麼事？
僅該金鑰的新請求會立刻被拒，帳戶其餘餘額與其他工具金鑰完全不受影響。
$p2_zh_tw_m$)
    ) AS v(locale, slug, source_hash, title, description, markdown) ON TRUE
    ON CONFLICT DO NOTHING
    RETURNING post_id, locale, slug, title, description, markdown, image_ids
)
INSERT INTO blog_translation_publications (post_id, locale, slug, title, description, markdown, image_ids)
SELECT t.post_id, t.locale, t.slug, t.title, t.description, t.markdown, t.image_ids
FROM inserted_tr t
JOIN inserted_pub pub ON pub.post_id = t.post_id
ON CONFLICT DO NOTHING;

-- Article 3: ai-model-api-pricing-comparison-claude-gpt-gemini
WITH inserted_post AS (
    INSERT INTO blog_posts (slug, title, description, markdown, revision, status, locale, updated_at)
    VALUES (
        'ai-model-api-pricing-comparison-claude-gpt-gemini',
        $p3_en_t$AI Model API Pricing Comparison: Claude, GPT & Gemini Transparent 1:1 USD Rates$p3_en_t$,
        $p3_en_d$Compare Claude, GPT, and Gemini API token prices, prompt caching discounts, and group-rate savings with 1:1 USD and USDT billing—plus how to calculate monthly savings.$p3_en_d$,
        $p3_en_m$## Quick Answer

**Transparent 1:1 USD and USDT billing with discounted group multipliers lets engineering teams pay substantially less than official API list prices across Claude, GPT, and Gemini—with zero hidden exchange-rate markups or opaque credit conversions.** Every request is metered per input, output, and cache-read token directly in USD.

---

## Why Opaque Credit Packs Cost More Than You Think

Many third-party API resellers quote artificial internal "points" or inflated FX rates, hiding 20%–40% markups behind confusing math. With **1:1 USD / USDT balance accounting**, $100 topped up equals $100.00 in usable API credit, and group-rate discounts apply directly to official per-million-token benchmarks.

## Claude vs. GPT vs. Gemini: Pricing Structure & Workload Fit

Exact live rates update dynamically as providers revise list prices; check current numbers anytime in the [Model Plaza](/model-plaza):

| Model Tier | Representative Family | Official Billing Basis | Unified Gateway Advantage | Ideal Developer Workload |
| --- | --- | --- | --- | --- |
| **Frontier Reasoning** | Claude Opus / Flagship GPT Reasoning | High per-1M input & output list rate | Group-rate discount multiplier in USD | Architecture design, hard debugging |
| **Daily Coding Workhorse** | Claude Sonnet / Flagship GPT | Mid-tier per-1M token pricing | Group discount + prompt cache passthrough | Claude Code, Cursor, PR reviews |
| **Long-Context & Multimodal** | Gemini Pro | Long-context token pricing | Unified OpenAI/Gemini access, 1:1 USD | Large codebase analysis, docs, media |
| **High-Throughput Fast Tier** | Claude Haiku / GPT Mini / Gemini Flash | Low per-1M token pricing | Discounted fast-tier rates | Classification, CI checks, test generation |

---

## How Prompt Caching Multiplies Your Savings

Modern coding agents reuse the same system instructions, tool schemas, and repository headers across dozens of turns:

- **Anthropic Prompt Caching:** Cached reads cost up to 90% less than standard input tokens, and gateway group discounts apply on top.
- **OpenAI & Gemini Context Caching:** Automatic prefix caching dramatically reduces repeated prompt overhead for long-context workflows.
- **Per-Request Auditability:** Inspect exact input, output, cache creation, and cache read token counts in your usage logs to spot optimization opportunities.

---

## Estimate Monthly Spend with Model Plaza & Savings Calculator

1. Open the [Model Plaza](/model-plaza) to compare live input, output, and cache-read rates side by side across Claude, GPT, and Gemini.
2. Enter your estimated monthly input and output token volume in the built-in **Savings Calculator** on the [Model Plaza](/model-plaza) to see your projected monthly and annual savings vs. official API list pricing.
3. Benchmark latency and response quality across models in the [Playground](/playground) before updating production code.
4. Fund your balance 1:1 with card or USDT in [Billing & Top-Up](/purchase) and review our [Refund Policy](/refund-policy) anytime.

---

## Frequently Asked Questions

### Are there monthly seat fees or minimum spend commitments?
No. Pay strictly for the tokens you consume on a pay-as-you-go 1:1 USD basis, with no expiring monthly seats.

### How can I verify the exact price of a model before calling it?
Every active model's live per-1M token input, output, and cache price—along with its percentage savings vs. official list rates—is publicly listed in the [Model Plaza](/model-plaza).
$p3_en_m$,
        1,
        'published',
        'en',
        NOW() - INTERVAL '2 hours'
    )
    ON CONFLICT (slug) DO NOTHING
    RETURNING id, slug, title, description, markdown, revision, locale, updated_at
),
inserted_pub AS (
    INSERT INTO blog_publications (post_id, slug, title, description, markdown, revision, locale, published_at)
    SELECT id, slug, title, description, markdown, revision, locale, updated_at
    FROM inserted_post
    ON CONFLICT DO NOTHING
    RETURNING post_id
),
inserted_tr AS (
    INSERT INTO blog_translations (post_id, locale, slug, source_hash, title, description, markdown, image_ids, state, last_error, attempts)
    SELECT p.id, v.locale, v.slug, v.source_hash, v.title, v.description, v.markdown, '{}'::uuid[], 'ready', '', 0
    FROM inserted_post p
    JOIN (VALUES
        ('ja', 'ai-model-api-pricing-comparison-claude-gpt-gemini-ja', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_ja_t$AIモデル API 料金比較：Claude・GPT・Gemini の1:1 USD透明課金と節約術$p3_ja_t$, $p3_ja_d$Claude・GPT・GeminiのAIモデルAPI料金比較ガイド。1:1 USD/USDT透明課金、グループ割引、プロンプトキャッシュ節約効果、Model Plaza料金試算の使い方を解説。$p3_ja_d$, $p3_ja_m$## 結論（Answer First）

**AIモデル API の料金比較で最も重要なのは「1:1 USD / USDT の透明課金」と「グループ割引倍率＋プロンプトキャッシュ透過」の掛け合わせです。** 独自ポイント換算や隠れた為替マージンなしで、Claude・GPT・Gemini の実効単価を公式定価より大幅に抑えられます。

---

## 独自ポイント制より 1:1 USD 透明課金が有利な理由

一般的な仲介サービスでは独自クレジット換算により実質 20%〜40% の上乗せが見えにくくなります。1:1 USD / USDT 建てなら $100 チャージ = $100.00 の利用可能残高となり、公式 100 万トークン単価に対する割引率が明確に把握できます。

## Claude・GPT・Gemini 料金体系と用途別比較

最新のリアルタイム単価と公式比の割引率は [Model Plaza（モデル一覧・料金比較）](/model-plaza) でいつでも確認できます。

| モデル層 | 代表モデル系統 | 公式課金ベース | 統合ゲートウェイのメリット | 主な開発用途 |
| --- | --- | --- | --- | --- |
| **最上位推論モデル** | Claude Opus / 上位 GPT 推論 | 高単価（100万トークン基準） | USD 建てグループ割引倍率を適用 | 設計レビュー、難解なバグ調査 |
| **日常開発主力モデル** | Claude Sonnet / 主力 GPT | 中単価トークン課金 | グループ割引＋キャッシュ透過 | Claude Code、Cursor、PR レビュー |
| **長文・マルチモーダル** | Gemini Pro | 長文コンテキスト課金 | OpenAI / Gemini 統合アクセス | 大規模コード解析、ドキュメント処理 |
| **高速・低コスト層** | Claude Haiku / GPT Mini / Gemini Flash | 低単価トークン課金 | 高速層にも割引レート適用 | 分類、CI チェック、テスト自動生成 |

---

## プロンプトキャッシュで節約効果を最大化

- **Anthropic プロンプトキャッシュ：** 同一プレフィックスのキャッシュ読み取りにより入力トークン費用を最大 90% 削減し、さらにグループ割引が適用されます。
- **OpenAI / Gemini コンテキストキャッシュ：** 反復するシステムプロンプトやリポジトリ要約の送信コストを大幅圧縮。
- **リクエスト単位の明細確認：** 入力・出力・キャッシュ作成／読み取りトークンをすべて USD 単位で可視化できます。

---

## Model Plaza と節約シミュレーターの使い方

1. [Model Plaza](/model-plaza) で Claude・GPT・Gemini の最新入力・出力・キャッシュ単価を一覧比較します。
2. ページ内の **Savings Calculator（節約シミュレーター）** に月間トークン量を入力し、公式 API との差額を確認します。
3. 本番投入前に [Playground](/playground) で応答速度と品質を比較検証します。
4. [チャージ・購入ページ](/purchase) からカードまたは USDT で 1:1 チャージでき、[返金ポリシー](/refund-policy) も明示されています。

---

## よくある質問（FAQ）

### 月額固定費や最低利用金額はありますか？
ありません。使ったトークン分だけを 1:1 USD で支払う完全従量課金制です。

### 呼び出し前に正確なモデル単価を確認できますか？
はい。各モデルの最新 100 万トークン単価と公式比の割引率は [Model Plaza](/model-plaza) に公開されています。
$p3_ja_m$),
        ('de', 'ai-model-api-pricing-comparison-claude-gpt-gemini-de', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_de_t$KI-Modell-API-Preisvergleich: Claude, GPT & Gemini günstig mit 1:1 USD-Abrechnung$p3_de_t$, $p3_de_d$Vergleichen Sie Claude, GPT und Gemini API-Preise mit transparenter 1:1 USD/USDT-Abrechnung, Prompt-Caching-Rabatten und Gruppenkonditionen – OpenAI API Kosten sparen.$p3_de_d$, $p3_de_m$## Kurzantwort

**Mit transparenter 1:1-USD-/USDT-Abrechnung und rabattierten Gruppenfaktoren lassen sich Claude API günstig nutzen und OpenAI API Kosten sparen – ganz ohne versteckte Wechselkursaufschläge oder undurchsichtige Credit-Pakete.** Jede Anfrage wird exakt pro Input-, Output- und Cache-Read-Token in USD abgerechnet.

---

## Warum intransparente Credit-Pakete teurer sind

Viele Reseller rechnen über künstliche Punkte ab und verstecken 20 %–40 % Aufschlag. Bei echter **1:1-USD-/USDT-Abrechnung** entsprechen 100 USD Aufladung exakt 100,00 USD Guthaben, und Gruppenrabatte wirken direkt auf die offiziellen Listenpreise je Million Token.

## Claude vs. GPT vs. Gemini im Preis- und Einsatzvergleich

Alle aktuellen Live-Preise finden Sie jederzeit im [Model Plaza](/model-plaza):

| Modellklasse | Beispiel-Familie | Offizielle Preisbasis | Vorteil im einheitlichen Gateway | Typischer Entwickler-Einsatz |
| --- | --- | --- | --- | --- |
| **Frontier Reasoning** | Claude Opus / Flaggschiff-GPT | Hohe Listenpreise je 1 Mio. Token | Gruppenrabatt direkt in USD | Architektur, komplexes Debugging |
| **Coding-Allrounder** | Claude Sonnet / Flaggschiff-GPT | Mittlere Token-Preise | Gruppenrabatt + Prompt-Caching | Claude Code, Cursor, Code-Reviews |
| **Long-Context & Multimodal** | Gemini Pro | Langkontext-Abrechnung | Einheitlicher Zugriff, 1:1 USD | Große Codebasen, Dokumentation |
| **High-Speed-Klasse** | Claude Haiku / GPT Mini / Gemini Flash | Günstige Listenpreise | Zusätzliche Gruppenkonditionen | Klassifikation, CI-Prüfungen, Tests |

---

## Wie Prompt-Caching die Ersparnis vervielfacht

- **Anthropic Prompt-Caching:** Wiederholte System-Prompts und Repository-Kontexte werden bis zu 90 % günstiger gelesen – zusätzlich zum Gruppenrabatt.
- **OpenAI & Gemini Context-Caching:** Automatisches Prefix-Caching senkt wiederkehrende Eingabekosten erheblich.
- **Volle Transparenz je Request:** Input-, Output- und Cache-Token sind pro Aufruf nachvollziehbar.

---

## Monatliche Ersparnis im Model Plaza berechnen

1. Öffnen Sie den [Model Plaza](/model-plaza) für den Live-Vergleich von Claude, GPT und Gemini.
2. Nutzen Sie den integrierten **Savings Calculator**, um Ihr monatliches Sparpotenzial gegenüber offiziellen Listenpreisen zu kalkulieren.
3. Vergleichen Sie Latenz und Antwortqualität direkt im [Playground](/playground).
4. Laden Sie Guthaben 1:1 per Karte oder USDT unter [Guthaben aufladen](/purchase) auf; Details stehen in der [Rückerstattungsrichtlinie](/refund-policy).

---

## Häufig gestellte Fragen (FAQ)

### Gibt es monatliche Grundgebühren oder Mindestumsätze?
Nein. Sie zahlen ausschließlich Ihren tatsächlichen Token-Verbrauch nach 1:1-USD-Guthaben.

### Wo sehe ich die exakten Preise vor dem API-Aufruf?
Alle aktuellen Preise pro 1 Million Token sowie die prozentuale Ersparnis gegenüber den offiziellen Tarifen stehen öffentlich im [Model Plaza](/model-plaza).
$p3_de_m$),
        ('fr', 'ai-model-api-pricing-comparison-claude-gpt-gemini-fr', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_fr_t$Comparatif des prix API IA : Claude, GPT et Gemini avec facturation USD 1:1$p3_fr_t$, $p3_fr_d$Comparez les tarifs API de Claude, GPT et Gemini avec facturation transparente USD/USDT 1:1, remises de groupe et prompt caching, plus le calculateur d'économies.$p3_fr_d$, $p3_fr_m$## Réponse rapide

**Une facturation transparente USD et USDT 1:1 associée à des tarifs de groupe réduits permet d'accéder à une API Claude moins cher ainsi qu'à GPT et Gemini bien en dessous des prix catalogue officiels, sans marge de change cachée.** Chaque requête est facturée au token réel (entrée, sortie, lecture de cache).

---

## Pourquoi les packs de crédits opaques coûtent plus cher

Les systèmes de points internes masquent souvent 20 % à 40 % de surcoût. Avec une **comptabilité USD / USDT 1:1**, 100 $ rechargés représentent exactement 100,00 $ de crédit utilisable, et les remises de groupe s'appliquent directement sur les grilles officielles par million de tokens.

## Tableau comparatif : Claude, GPT et Gemini

Consultez les prix en direct dans le [Model Plaza](/model-plaza) :

| Catégorie | Famille représentative | Base tarifaire officielle | Avantage de la passerelle unifiée | Cas d'usage idéal |
| --- | --- | --- | --- | --- |
| **Raisonnement avancé** | Claude Opus / GPT phare | Tarif élevé par 1M de tokens | Multiplicateur de groupe en USD | Architecture, débogage complexe |
| **Développement quotidien** | Claude Sonnet / GPT standard | Tarif intermédiaire par 1M | Remise de groupe + prompt caching | Claude Code, Cursor, revues de PR |
| **Contexte long & multimodal** | Gemini Pro | Tarification grand contexte | Accès unifié 1:1 USD | Analyse de dépôts volumineux |
| **Modèles rapides** | Claude Haiku / GPT Mini / Gemini Flash | Tarif économique par 1M | Remise sur le palier rapide | Classification, CI, tests unitaires |

---

## L'effet levier du Prompt Caching

- **Prompt Caching Anthropic :** Jusqu'à 90 % d'économie sur les lectures répétées, cumulable avec les tarifs de groupe.
- **Caching OpenAI et Gemini :** Réduction automatique des préfixes répétés dans les longs contextes.
- **Audit précis par appel :** Suivi exact des tokens d'entrée, de sortie et de cache en USD.

---

## Estimer vos économies mensuelles

1. Rendez-vous dans [Model Plaza](/model-plaza) pour comparer les tarifs temps réel de Claude, GPT et Gemini.
2. Saisissez votre volume mensuel dans le **calculateur d'économies** intégré pour mesurer le gain face aux tarifs officiels.
3. Testez les réponses dans le [Playground](/playground) avant la mise en production.
4. Rechargez en 1:1 par carte ou USDT sur [Recharge & Facturation](/purchase) et consultez la [Politique de remboursement](/refund-policy).

---

## Foire aux questions (FAQ)

### Y a-t-il un abonnement mensuel ou un engagement minimal ?
Non. Vous payez uniquement les tokens consommés en USD 1:1, sans siège mensuel fixe.

### Où vérifier le prix exact d'un modèle avant un appel ?
Chaque tarif par million de tokens et le pourcentage d'économie face au prix officiel sont publiés en temps réel dans [Model Plaza](/model-plaza).
$p3_fr_m$),
        ('es', 'ai-model-api-pricing-comparison-claude-gpt-gemini-es', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_es_t$Comparativa de precios de API IA: Claude, GPT y Gemini con facturación USD 1:1$p3_es_t$, $p3_es_d$Compara precios por token de las API de Claude, GPT y Gemini con facturación transparente 1:1 USD/USDT, descuentos de grupo, caché de prompts y calculadora de ahorro.$p3_es_d$, $p3_es_m$## Respuesta rápida

**La facturación transparente 1:1 en USD y USDT junto con tarifas de grupo con descuento permite pagar mucho menos que las tarifas oficiales en Claude, GPT y Gemini, sin márgenes ocultos de tipo de cambio ni créditos confusos.** Cada solicitud se contabiliza exactamente por token de entrada, salida y lectura de caché.

---

## Por qué los paquetes de créditos opacos encarecen tu gasto

Muchos intermediarios convierten tu dinero en puntos internos ocultando recargos del 20 % al 40 %. Con **saldo 1:1 USD / USDT**, $100 recargados equivalen a $100.00 de consumo real y los descuentos de grupo se aplican sobre las tarifas oficiales por millón de tokens.

## Comparativa de niveles: Claude vs. GPT vs. Gemini

Revisa los precios en vivo actualizados en el [Model Plaza](/model-plaza):

| Nivel de modelo | Familia representativa | Base oficial | Ventaja de la pasarela unificada | Uso recomendado |
| --- | --- | --- | --- | --- |
| **Razonamiento avanzado** | Claude Opus / GPT insignia | Precio alto por 1M tokens | Multiplicador con descuento en USD | Arquitectura y depuración compleja |
| **Desarrollo diario** | Claude Sonnet / GPT estándar | Tarifa intermedia por 1M | Descuento de grupo + prompt caching | Claude Code, Cursor, revisión de PR |
| **Contexto largo y multimodal** | Gemini Pro | Tarifa de contexto extenso | Acceso unificado 1:1 USD | Análisis de repositorios grandes |
| **Alta velocidad y bajo costo** | Claude Haiku / GPT Mini / Gemini Flash | Tarifa baja por 1M | Tarifa optimizada por grupo | Clasificación, CI y generación de tests |

---

## Cómo el Prompt Caching multiplica el ahorro

- **Prompt Caching de Anthropic:** Hasta un 90 % de descuento en lecturas repetidas, acumulable con las tarifas de grupo.
- **Caché de contexto OpenAI y Gemini:** Reduce automáticamente el costo de prefijos repetidos.
- **Trazabilidad por solicitud:** Visualiza tokens de entrada, salida y caché en USD exactos.

---

## Calcula tu ahorro mensual con Model Plaza

1. Abre el [Model Plaza](/model-plaza) para comparar tarifas en directo de Claude, GPT y Gemini.
2. Usa la **Calculadora de ahorro** integrada con tu volumen mensual estimado de tokens.
3. Compara latencia y calidad en el [Playground](/playground).
4. Recarga 1:1 con tarjeta o USDT en [Recargas y Facturación](/purchase) y revisa nuestra [Política de reembolsos](/refund-policy).

---

## Preguntas frecuentes (FAQ)

### ¿Existen cuotas mensuales por asiento o consumo mínimo?
No. Solo pagas por los tokens que utilizas bajo esquema 1:1 USD de pago por uso.

### ¿Cómo verifico el precio exacto antes de llamar a un modelo?
Todos los precios en vivo por millón de tokens y el ahorro porcentual frente a la tarifa oficial están disponibles en el [Model Plaza](/model-plaza).
$p3_es_m$),
        ('ko', 'ai-model-api-pricing-comparison-claude-gpt-gemini-ko', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_ko_t$AI 모델 API 가격 비교: Claude·GPT·Gemini 1:1 USD 투명 과금 및 절감 가이드$p3_ko_t$, $p3_ko_d$Claude, GPT, Gemini API 토큰 요금 비교부터 1:1 USD/USDT 투명 결제, 프롬프트 캐싱 할인, Model Plaza 절감 계산기 활용법까지 한눈에 정리했습니다.$p3_ko_d$, $p3_ko_m$## 핵심 요약

**1:1 USD·USDT 투명 정산과 그룹 할인 요율을 결합하면 숨겨진 환율 마진이나 불투명한 포인트 전환 없이 Claude, GPT, Gemini API를 공식 정가보다 훨씬 저렴하게 사용할 수 있습니다.** 모든 요청은 입력·출력·캐시 읽기 토큰 단위로 USD 기준 정산됩니다.

---

## 불투명한 크레딧 팩보다 1:1 USD 정산이 유리한 이유

자체 포인트 제도는 20%~40%의 숨은 마진을 가리기 쉽습니다. **1:1 USD / USDT 잔액 체계**에서는 $100 충전 시 그대로 $100.00의 API 크레딧이 제공되며 공식 100만 토큰 단가 대비 할인 배율이 투명하게 공개됩니다.

## Claude vs GPT vs Gemini 가격 구조 및 작업별 비교

실시간 모델별 단가는 [Model Plaza](/model-plaza)에서 언제든지 확인할 수 있습니다.

| 모델 티어 | 대표 모델군 | 공식 과금 기준 | 통합 게이트웨이 강점 | 추천 개발 작업 |
| --- | --- | --- | --- | --- |
| **최상위 추론** | Claude Opus / 플래그십 GPT 추론 | 높은 100만 토큰 정가 | USD 그룹 할인 배율 적용 | 아키텍처 설계, 고난도 디버깅 |
| **일상 코딩 주력** | Claude Sonnet / 주력 GPT | 중간 100만 토큰 정가 | 그룹 할인 + 프롬프트 캐시 유지 | Claude Code, Cursor, PR 리뷰 |
| **초장문·멀티모달** | Gemini Pro | 장문 컨텍스트 단가 | OpenAI/Gemini 통합 1:1 USD | 대형 저장소 분석, 문서 처리 |
| **고속·저비용** | Claude Haiku / GPT Mini / Gemini Flash | 저단가 100만 토큰 요율 | 경량 티어 할인 요율 | 분류, CI 검사, 단위 테스트 생성 |

---

## 프롬프트 캐싱으로 절감 효과 극대화

- **Anthropic 프롬프트 캐싱:** 반복되는 컨텍스트 읽기 비용을 최대 90% 절감하며 그룹 할인과 중복 적용됩니다.
- **OpenAI·Gemini 컨텍스트 캐싱:** 긴 시스템 프롬프트와 코드 요약의 반복 전송 비용을 자동 절감합니다.
- **요청별 투명한 로그:** 입력, 출력, 캐시 생성/읽기 토큰을 USD 단위로 바로 추적할 수 있습니다.

---

## Model Plaza와 절감 계산기 활용하기

1. [Model Plaza](/model-plaza)에서 Claude·GPT·Gemini의 최신 입력/출력/캐시 단가를 비교합니다.
2. 페이지 내 **절감 계산기(Savings Calculator)**에 월간 예상 토큰을 입력해 공식 API 대비 절약액을 확인합니다.
3. [Playground](/playground)에서 응답 품질과 속도를 직접 검증합니다.
4. [충전 및 결제](/purchase)에서 카드 또는 USDT로 1:1 충전하고 [환불 정책](/refund-policy)을 확인할 수 있습니다.

---

## 자주 묻는 질문 (FAQ)

### 월간 고정 좌석 비용이나 최소 약정이 있나요?
아니요. 사용한 토큰만큼만 1:1 USD로 차감되는 종량제입니다.

### 호출 전에 정확한 모델 요율을 확인할 수 있나요?
네. 활성 모델의 100만 토큰당 단가와 공식 대비 절감률은 [Model Plaza](/model-plaza)에 실시간 공개됩니다.
$p3_ko_m$),
        ('pt-BR', 'ai-model-api-pricing-comparison-claude-gpt-gemini-pt-br', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_pt_br_t$Comparativo de preços de API de IA: Claude, GPT e Gemini com cobrança USD 1:1$p3_pt_br_t$, $p3_pt_br_d$Compare preços por token das APIs Claude, GPT e Gemini com cobrança transparente 1:1 em USD e USDT, descontos de grupo, prompt caching e calculadora de economia.$p3_pt_br_d$, $p3_pt_br_m$## Resposta rápida

**A cobrança transparente 1:1 em USD e USDT combinada com descontos de grupo permite pagar muito menos do que o preço de tabela oficial em Claude, GPT e Gemini, sem taxas ocultas de câmbio ou créditos confusos.** Cada chamada é contabilizada por token de entrada, saída e leitura de cache em USD.

---

## Por que pacotes de créditos opacos custam mais caro

Muitos intermediários usam pontos internos que escondem margens de 20% a 40%. Com **saldo 1:1 em USD / USDT**, US$ 100 recarregados valem exatamente US$ 100,00 em consumo real, aplicando descontos de grupo diretamente sobre a tabela oficial por milhão de tokens.

## Comparativo: Claude vs. GPT vs. Gemini

Confira os valores em tempo real no [Model Plaza](/model-plaza):

| Camada de modelo | Família principal | Base oficial | Vantagem do gateway unificado | Melhor uso para devs |
| --- | --- | --- | --- | --- |
| **Raciocínio avançado** | Claude Opus / GPT avançado | Preço alto por 1M tokens | Multiplicador de grupo em USD | Arquitetura e depuração complexa |
| **Coding no dia a dia** | Claude Sonnet / GPT principal | Preço intermediário por 1M | Desconto de grupo + prompt caching | Claude Code, Cursor, revisão de PR |
| **Contexto longo e multimodal** | Gemini Pro | Preço de contexto estendido | Acesso unificado 1:1 USD | Análise de grandes repositórios |
| **Alta velocidade e baixo custo** | Claude Haiku / GPT Mini / Gemini Flash | Preço baixo por 1M | Tarifa otimizada por grupo | Classificação, CI e geração de testes |

---

## Como o Prompt Caching multiplica sua economia

- **Prompt Caching da Anthropic:** Reduz em até 90% o custo de leituras repetidas, somado ao desconto de grupo.
- **Cache de contexto OpenAI e Gemini:** Corta automaticamente o custo de prefixos repetidos em sessões longas.
- **Auditoria por requisição:** Acompanhe tokens de entrada, saída e cache em USD exatos.

---

## Estime sua economia mensal no Model Plaza

1. Acesse o [Model Plaza](/model-plaza) para comparar preços ao vivo de Claude, GPT e Gemini.
2. Informe seu volume mensal na **Calculadora de Economia** integrada para ver a diferença frente à tabela oficial.
3. Teste latência e qualidade no [Playground](/playground).
4. Recarregue 1:1 com cartão ou USDT em [Recarga e Cobrança](/purchase) e consulte nossa [Política de Reembolso](/refund-policy).

---

## Perguntas frequentes (FAQ)

### Existe mensalidade por assento ou gasto mínimo?
Não. Você paga estritamente pelos tokens consumidos no modelo pré-pago 1:1 USD.

### Onde confirmo o preço exato antes de chamar um modelo?
Todos os valores por milhão de tokens e o percentual de economia em relação à tabela oficial ficam visíveis em tempo real no [Model Plaza](/model-plaza).
$p3_pt_br_m$),
        ('zh', 'ai-model-api-pricing-comparison-claude-gpt-gemini-zh', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_zh_t$AI 模型 API 价格对比：Claude、GPT 与 Gemini 1:1 USD 透明计费指南$p3_zh_t$, $p3_zh_d$全面对比 Claude、GPT 与 Gemini API 每百万 Token 单价、分组倍率折扣与 Prompt Caching 叠加省钱方案，并教你用模型广场和省钱计算器测算月度预算。$p3_zh_d$, $p3_zh_m$## 核心结论

**采用 1:1 USD / USDT 透明余额计费并叠加分组倍率折扣后，开发者调用 Claude、GPT 与 Gemini API 的实际单价可显著低于官方直连原价，且不存在隐藏汇率加价或模糊积分换算。** 每次请求的输入、输出与缓存读取 Token 均以美元精确透明结算。

---

## 为什么 1:1 USD 计费比不透明“积分包”更划算

许多第三方 API 平台通过自定义积分或高溢价汇率隐蔽加收 20%–40% 成本。采用 **1:1 USD / USDT 计费**时，充值 $100 即得 $100.00 可用额度，分组折扣直接作用于官方每百万 Token 标价，成本一目了然。

## Claude vs GPT vs Gemini 价格梯度与适用场景对比

各模型实时价格随上游调整同步更新，请随时在 [模型广场（Model Plaza）](/model-plaza) 查看最新费率：

| 模型层级 | 代表模型系列 | 官方计价基准 | 统一网关核心优势 | 适用研发场景 |
| --- | --- | --- | --- | --- |
| **旗舰推理层** | Claude Opus / 旗舰 GPT 推理 | 较高每百万 Token 标价 | USD 分组倍率直降 | 架构设计、复杂故障排查 |
| **主力编码层** | Claude Sonnet / 主力 GPT | 中档每百万 Token 标价 | 分组折扣 + Prompt Caching 透传 | Claude Code、Cursor、PR 评审 |
| **超长上下文与多模态** | Gemini Pro | 长上下文分层计费 | 统一 OpenAI/Gemini 接口 1:1 USD | 大仓库源码分析、长文档处理 |
| **高频轻量层** | Claude Haiku / GPT Mini / Gemini Flash | 低单价每百万 Token | 轻量层级同样享分组折扣 | 文本分类、CI 检查、单测生成 |

---

## Prompt Caching 如何放大省钱幅度

- **Anthropic Prompt Caching：** 重复上下文的缓存读取成本最高直降 90%，并叠加网关分组折扣。
- **OpenAI 与 Gemini 上下文缓存：** 自动命中前缀缓存，大幅削减多轮对话的重复输入开销。
- **请求级明细可审计：** 每次调用的输入、输出、缓存写入与缓存读取 Token 均以 USD 精确展示。

---

## 使用模型广场与省钱计算器测算月度开支

1. 打开 [模型广场（Model Plaza）](/model-plaza)，并排对比 Claude、GPT 与 Gemini 的实时输入、输出及缓存读取价格。
2. 在页面内置的 **省钱计算器（Savings Calculator）** 中输入预计月度 Token 用量，自动算出相对官方直连的月度与年度节省额。
3. 上线前在 [在线调试台（Playground）](/playground) 实测不同模型的延迟与输出质量。
4. 前往 [充值与账单](/purchase) 使用银行卡或 USDT 按 1:1 充值，并可随时查阅 [退款政策](/refund-policy)。

---

## 常见问题（FAQ）

### 是否有按月收取的席位费或最低消费门槛？
没有。完全按实际消耗 Token 进行 1:1 USD 按量付费，无过期月费包袱。

### 调用前如何确认某个模型的准确费率？
所有已上线模型的实时每百万 Token 输入、输出、缓存单价及相对官方的节省比例均公开展示在 [模型广场](/model-plaza)。
$p3_zh_m$),
        ('zh-TW', 'ai-model-api-pricing-comparison-claude-gpt-gemini-zh-tw', '7e71c39edf189d887e77ee2ca464028ce75d5cf2a4d1b607d50dc2dabe277878', $p3_zh_tw_t$AI 模型 API 價格比較：Claude、GPT 與 Gemini 1:1 USD 透明計費指南$p3_zh_tw_t$, $p3_zh_tw_d$比較 Claude、GPT 與 Gemini API 每百萬 Token 費率、分組折扣與 Prompt Caching 疊加省費效益，並介紹模型廣場與省費試算器用法。$p3_zh_tw_d$, $p3_zh_tw_m$## 核心結論

**透過 1:1 USD／USDT 透明餘額計費並疊加分組倍率折扣，開發者呼叫 Claude、GPT 與 Gemini API 的實際單價可大幅低於官方原價，且沒有隱藏匯率加價或模糊點數換算。** 每筆請求的輸入、輸出與快取讀取 Token 均以美元精確結算。

---

## 為什麼 1:1 USD 計費比不透明「點數包」更划算

不少第三方平台透過自訂點數或加價匯率隱藏 20%–40% 成本。採用 **1:1 USD／USDT 透明計費**時，儲值 $100 即獲得 $100.00 可用額度，分組折扣直接套用於官方每百萬 Token 標價，帳目清晰可核對。

## Claude vs GPT vs Gemini 費率層級與適用情境

最新即時費率請隨時前往 [模型廣場（Model Plaza）](/model-plaza) 查詢：

| 模型層級 | 代表模型系列 | 官方計費基準 | 統一閘道優勢 | 推薦開發情境 |
| --- | --- | --- | --- | --- |
| **旗艦推理層** | Claude Opus / 旗艦 GPT 推理 | 較高每百萬 Token 標價 | USD 分組折扣倍率 | 系統架構設計、疑難除錯 |
| **主力開發層** | Claude Sonnet / 主力 GPT | 中階每百萬 Token 標價 | 分組折扣 + Prompt Caching 透傳 | Claude Code、Cursor、PR 審查 |
| **超長上下文與多模態** | Gemini Pro | 長上下文費率 | 統一 OpenAI/Gemini 介面 1:1 USD | 大型程式碼庫分析、長文件處理 |
| **高頻輕量層** | Claude Haiku / GPT Mini / Gemini Flash | 低單價每百萬 Token | 輕量層同享分組折扣 | 分類任務、CI 檢查、單元測試 |

---

## Prompt Caching 如何加倍放大省費效益

- **Anthropic Prompt Caching：** 重複上下文快取讀取費用最高省 90%，並與閘道分組折扣疊加。
- **OpenAI 與 Gemini 上下文快取：** 自動命中前綴快取，大幅壓低多輪對話重複輸入費用。
- **逐筆明細透明：** 每筆請求的輸入、輸出、快取寫入與讀取 Token 皆以 USD 清楚列示。

---

## 使用模型廣場與省費試算器估算月預算

1. 開啟 [模型廣場（Model Plaza）](/model-plaza)，並排比較 Claude、GPT 與 Gemini 的即時單價。
2. 在內建 **省費試算器（Savings Calculator）** 輸入每月預估 Token 量，查看相較官方定價的月／年節省金額。
3. 上線前可先至 [Playground](/playground) 實測延遲與輸出品質。
4. 前往 [儲值與帳單](/purchase) 以信用卡或 USDT 1:1 儲值，並可隨時參閱 [退款政策](/refund-policy)。

---

## 常見問題（FAQ）

### 需要支付每月席位費或最低消費承諾嗎？
不需要。完全採 1:1 USD 依實際 Token 用量計費，無月費綁約。

### 呼叫前如何確認單一模型的確切價格？
所有模型每百萬 Token 的輸入、輸出、快取單價與相較官方的省費比例皆公開顯示於 [模型廣場](/model-plaza)。
$p3_zh_tw_m$)
    ) AS v(locale, slug, source_hash, title, description, markdown) ON TRUE
    ON CONFLICT DO NOTHING
    RETURNING post_id, locale, slug, title, description, markdown, image_ids
)
INSERT INTO blog_translation_publications (post_id, locale, slug, title, description, markdown, image_ids)
SELECT t.post_id, t.locale, t.slug, t.title, t.description, t.markdown, t.image_ids
FROM inserted_tr t
JOIN inserted_pub pub ON pub.post_id = t.post_id
ON CONFLICT DO NOTHING;

-- Article 4: zero-data-retention-privacy-architecture-for-developers
WITH inserted_post AS (
    INSERT INTO blog_posts (slug, title, description, markdown, revision, status, locale, updated_at)
    VALUES (
        'zero-data-retention-privacy-architecture-for-developers',
        $p4_en_t$Zero Data Retention & GDPR Privacy Architecture for Production AI Codebases$p4_en_t$,
        $p4_en_d$How a Zero Data Retention AI API gateway protects proprietary source code: what is logged vs never stored, GDPR JSON export, self-service deletion, and Japan Tokushoho.$p4_en_d$,
        $p4_en_m$## Quick Answer

**A Zero Data Retention (ZDR) AI API gateway streams prompts and code completions directly to upstream model providers without writing request payloads or responses to disk, logging only minimal billing and security metadata.** Combined with self-service GDPR JSON export, one-click account deletion, and transparent commercial disclosures, engineering teams can adopt frontier AI coding tools without exposing proprietary source code.

---

## What We Log vs. What We Never Store

Security and compliance reviews need a clear boundary between operational telemetry and customer payload data:

| Data Category | Stored in Gateway? | Retention Purpose |
| --- | --- | --- |
| **Prompt text, source code & system instructions** | **Never stored** | Streamed in memory only; zero disk persistence |
| **Model completions, diffs & tool-call outputs** | **Never stored** | Streamed back to client; never logged or trained on |
| **Uploaded images / multimodal attachments** | **Never stored** | Forwarded ephemerally over TLS only |
| **Token counts & USD cost per request** | Logged | Transparent 1:1 billing, spend caps & usage analytics |
| **Model ID, HTTP status & latency (ms)** | Logged | Health monitoring, error diagnostics & SLA tracking |
| **API key hash & billing account metadata** | Stored (encrypted/hashed) | Authentication, rate limits & payment receipts |

Review the complete legal commitments in our [Privacy & Zero Data Retention Policy](/privacy).

---

## End-to-End Request Security Architecture

1. **TLS Encryption in Transit:** Every API call from Claude Code, Cursor, Cline, Codex CLI, or your backend services is encrypted end to end via HTTPS/TLS.
2. **Memory-Only Streaming Relay:** Request and response bodies pass through stateless streaming buffers without touching database tables or object storage.
3. **Scoped API Keys & Least Privilege:** Issue separate keys per repository, CI runner, or team member in [API Keys](/keys) and revoke any key instantaneously without disturbing other workloads.
4. **Zero Model Training:** Customer prompts and outputs are never collected, aggregated, or used to train or fine-tune any AI model.

---

## Self-Service GDPR Controls & International Compliance

Developer teams in Europe, North America, and Japan need concrete, verifiable controls—not slow support ticket queues:

- **One-Click GDPR JSON Data Export:** Download a complete, machine-readable JSON archive of your account profile, API key metadata, usage logs, and billing records directly from [Profile & Privacy Settings](/profile).
- **Self-Service Account Deletion:** Permanently delete your account and associated personal data directly in [Profile & Privacy Settings](/profile) whenever a project ends.
- **Transparent Commercial & Refund Policies:** Clear refund rules are published in our [Refund Policy](/refund-policy), and Japanese commercial transaction disclosures (特定商取引法に基づく表記) are publicly accessible on our [Japan Tokushoho Disclosure](/legal/tokushoho) page.

---

## Frequently Asked Questions

### Can platform administrators read my Claude Code or Cursor prompts?
No. Because prompts and completions are never persisted to logs or databases, neither support staff nor administrators can read your conversation contents or source code.

### How can my security team verify compliance documentation?
Share our public [Privacy & Zero Data Retention Policy](/privacy), [Refund Policy](/refund-policy), and [Japan Tokushoho Disclosure](/legal/tokushoho) pages, and test GDPR JSON export directly from [Profile](/profile).
$p4_en_m$,
        1,
        'published',
        'en',
        NOW() - INTERVAL '3 hours'
    )
    ON CONFLICT (slug) DO NOTHING
    RETURNING id, slug, title, description, markdown, revision, locale, updated_at
),
inserted_pub AS (
    INSERT INTO blog_publications (post_id, slug, title, description, markdown, revision, locale, published_at)
    SELECT id, slug, title, description, markdown, revision, locale, updated_at
    FROM inserted_post
    ON CONFLICT DO NOTHING
    RETURNING post_id
),
inserted_tr AS (
    INSERT INTO blog_translations (post_id, locale, slug, source_hash, title, description, markdown, image_ids, state, last_error, attempts)
    SELECT p.id, v.locale, v.slug, v.source_hash, v.title, v.description, v.markdown, '{}'::uuid[], 'ready', '', 0
    FROM inserted_post p
    JOIN (VALUES
        ('ja', 'zero-data-retention-privacy-architecture-for-developers-ja', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_ja_t$開発者のためのゼロデータ保持（ZDR）・GDPR・特商法対応プライバシー設計$p4_ja_t$, $p4_ja_d$本番ソースコードを守るゼロデータ保持（ZDR）AI APIゲートウェイの設計。記録対象と非保存データの明確な区分、GDPR JSONエクスポート、自己削除、特定商取引法表示を解説。$p4_ja_d$, $p4_ja_m$## 結論（Answer First）

**ゼロデータ保持（ZDR）対応の AI API ゲートウェイでは、プロンプトやソースコード、モデル応答をディスクやログへ一切保存せず、課金と障害監視に必要な最小限のメタデータのみを記録します。** さらにセルフサービスの GDPR JSON エクスポート、即時アカウント削除、日本の特定商取引法に基づく表記を備え、本番開発チームが安心して導入できます。

---

## 記録するデータ vs 一切保存しないデータ

情報セキュリティ審査で確認される境界を明確に区分しています。

| データ区分 | ゲートウェイへの保存 | 保持目的 |
| --- | --- | --- |
| **プロンプト本文・ソースコード・システム指示** | **一切保存しない** | メモリ上でストリーミング中継のみ（ディスク書き込みなし） |
| **モデル応答・コード差分・ツール出力** | **一切保存しない** | クライアントへ即時返却し、ログ保存や学習利用はゼロ |
| **画像・マルチモーダル添付データ** | **一切保存しない** | TLS 経由で一時転送のみ |
| **リクエスト別トークン数・USD 料金** | 記録する | 1:1 透明課金・支出上限管理・利用明細 |
| **モデル ID・HTTP ステータス・応答時間** | 記録する | 稼働監視・エラー解析・品質維持 |
| **API キーハッシュ・請求アカウント情報** | 保存（暗号化／ハッシュ） | 認証・アクセス制御・領収書発行 |

法的ポリシーの全文は [プライバシー・ゼロデータ保持ポリシー](/privacy) をご確認ください。

---

## 本番コードベースを守るセキュリティ設計

1. **全通信の TLS 暗号化：** Claude Code・Cursor・Cline・Codex CLI や自社サーバーからの通信はすべて HTTPS/TLS で保護されます。
2. **ステートレスなメモリ中継：** リクエストとレスポンスの本文はデータベースやストレージに書き込まれません。
3. **最小権限のキー分離：** [API キー管理](/keys) で案件・メンバー別にキーを分離し、不要時は即座に失効できます。
4. **AI 学習利用ゼロ：** 顧客プロンプトや生成コードを収集・再利用・学習することは一切ありません。

---

## GDPR セルフサービス機能と特定商取引法に基づく開示

- **ワンクリック GDPR JSON データエクスポート：** [プロフィール・プライバシー設定](/profile) からアカウント情報・利用明細・注文履歴を機械可読な JSON で即時ダウンロードできます。
- **セルフサービスによるアカウント削除：** プロジェクト終了時はサポート問い合わせ不要で [プロフィール設定](/profile) から即時削除可能です。
- **明確な返金・法令開示：** [返金ポリシー](/refund-policy) および日本の [特定商取引法に基づく表記](/legal/tokushoho) を常時公開しています。

---

## よくある質問（FAQ）

### 運営者やサポート担当が私のプロンプトやソースコードを閲覧できますか？
いいえ。本文はログやデータベースに保存されないため、運営側を含め第三者が内容を閲覧することは構造上できません。

### 社内のセキュリティ審査用に提出できる公開資料はありますか？
[プライバシーポリシー](/privacy)、[返金ポリシー](/refund-policy)、[特定商取引法に基づく表記](/legal/tokushoho) をそのままご共有いただけます。
$p4_ja_m$),
        ('de', 'zero-data-retention-privacy-architecture-for-developers-de', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_de_t$Zero Data Retention & DSGVO-Architektur für produktive KI-Codebasen$p4_de_t$, $p4_de_d$Wie ein Zero-Data-Retention-KI-Gateway Ihren Quellcode DSGVO-konform schützt: Protokollierungs-Matrix, DSGVO-JSON-Export, Selbstlöschung und Japan-Tokushoho-Angaben.$p4_de_d$, $p4_de_m$## Kurzantwort

**Ein KI-API-Gateway mit Zero Data Retention (ZDR) leitet Prompts und Code-Antworten ausschließlich im Arbeitsspeicher weiter, ohne Inhalte auf Datenträgern zu speichern – protokolliert werden nur minimale Abrechnungs- und Sicherheitsmetadaten.** Zusammen mit Self-Service-DSGVO-Export und sofortiger Kontolöschung eignet sich diese Architektur für produktive Engineering-Teams.

---

## Was wir protokollieren vs. was wir niemals speichern

| Datenkategorie | Im Gateway gespeichert? | Zweck |
| --- | --- | --- |
| **Prompts, Quellcode & System-Instruktionen** | **Niemals gespeichert** | Reines In-Memory-Streaming ohne Festplattenspeicherung |
| **Modellantworten, Diffs & Tool-Ausgaben** | **Niemals gespeichert** | Direkt an den Client gestreamt; kein Logging, kein Training |
| **Hochgeladene Bilder / Anhänge** | **Niemals gespeichert** | Nur flüchtige Weiterleitung über TLS |
| **Token-Zahlen & USD-Kosten pro Anfrage** | Protokolliert | Transparente 1:1-Abrechnung und Ausgabenlimits |
| **Modell-ID, HTTP-Status & Latenz (ms)** | Protokolliert | Betriebsüberwachung und Fehlerdiagnose |
| **API-Key-Hash & Abrechnungsmetadaten** | Gespeichert (gehasht/verschlüsselt) | Authentifizierung, Limits und Zahlungsbelege |

Alle verbindlichen Details finden Sie in unserer [Datenschutz- & Zero-Data-Retention-Richtlinie](/privacy).

---

## Sicherheitsarchitektur für Entwicklungsteams

1. **Ende-zu-Ende-TLS-Transportverschlüsselung** für Claude Code, Cursor, Cline, Codex CLI und Backend-SDKs.
2. **Zustandsloses Streaming** ohne Ablage von Nutzdaten in Datenbanken oder Object Storage.
3. **Granulare API-Schlüssel** unter [API-Schlüssel](/keys) mit sofortigem Widerruf pro Projekt oder CI-Job.
4. **Kein Modell-Training** auf Basis von Kundendaten.

---

## DSGVO-Selbstbedienung & Internationale Transparenz

- **DSGVO-JSON-Export mit einem Klick:** Laden Sie sämtliche Kontodaten, Schlüssel-Metadaten und Abrechnungseinträge direkt in den [Profileinstellungen](/profile) als JSON herunter.
- **Sofortige Selbstlöschung:** Löschen Sie Ihr Konto und zugehörige personenbezogene Daten jederzeit eigenständig unter [Profil](/profile).
- **Klare Richtlinien:** Transparente Erstattungsregeln in der [Rückerstattungsrichtlinie](/refund-policy) sowie gesetzliche japanische Handelsangaben unter [Japan Tokushoho](/legal/tokushoho).

---

## Häufig gestellte Fragen (FAQ)

### Können Administratoren meine Prompts oder meinen Quellcode einsehen?
Nein. Da weder Prompts noch Antworten persistiert werden, hat niemand Einblick in Ihre Inhalte.

### Welche Dokumente kann unser Compliance-Team prüfen?
Unsere öffentlichen Seiten [Datenschutz](/privacy), [Rückerstattungsrichtlinie](/refund-policy) und [Japan Tokushoho](/legal/tokushoho) stehen jederzeit bereit.
$p4_de_m$),
        ('fr', 'zero-data-retention-privacy-architecture-for-developers-fr', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_fr_t$Architecture Zero Data Retention et conformité RGPD pour les équipes tech$p4_fr_t$, $p4_fr_d$Comment une passerelle API IA Zero Data Retention protège votre code source : données journalisées vs jamais stockées, export JSON RGPD, suppression autonome et Tokushoho.$p4_fr_d$, $p4_fr_m$## Réponse rapide

**Une passerelle API IA Zero Data Retention (ZDR) relaie vos prompts et complétions de code uniquement en mémoire sans jamais les écrire sur disque, en ne journalisant que les métadonnées minimales de facturation et de sécurité.** Avec l'export JSON RGPD et la suppression autonome du compte, vos bases de code restent protégées.

---

## Ce que nous journalisons vs ce que nous ne stockons jamais

| Catégorie de données | Stocké dans la passerelle ? | Finalité |
| --- | --- | --- |
| **Prompts, code source et instructions système** | **Jamais stocké** | Transit en mémoire uniquement, zéro persistance disque |
| **Réponses du modèle, diffs et sorties d'outils** | **Jamais stocké** | Retournés en flux au client, jamais utilisés pour l'entraînement |
| **Images et pièces jointes multimodales** | **Jamais stocké** | Transmis de façon éphémère via TLS |
| **Nombre de tokens et coût USD par requête** | Journalisé | Facturation 1:1 transparente et plafonds de dépenses |
| **Identifiant modèle, statut HTTP et latence** | Journalisé | Supervision opérationnelle et diagnostic |
| **Empreinte de clé API et métadonnées de facturation** | Stocké (haché/chiffré) | Authentification, limites et reçus PDF |

Consultez nos engagements complets dans la [Politique de confidentialité et Zero Data Retention](/privacy).

---

## Contrôles RGPD en libre-service et transparence internationale

- **Export JSON RGPD en un clic :** Téléchargez l'ensemble de vos données de compte et journaux de facturation depuis [Profil & Confidentialité](/profile).
- **Suppression autonome du compte :** Supprimez définitivement votre compte sans attendre un ticket depuis [Profil](/profile).
- **Transparence commerciale :** Consultez notre [Politique de remboursement](/refund-policy) ainsi que les mentions légales japonaises sur la page [Tokushoho](/legal/tokushoho).
- **Isolation des clés :** Gérez vos clés par projet ou pipeline dans [Clés API](/keys).

---

## Foire aux questions (FAQ)

### Un administrateur peut-il lire mes prompts Claude Code ou Cursor ?
Non. Les contenus de prompts et réponses ne sont jamais enregistrés en base ni dans les journaux.

### Comment préparer une revue de sécurité interne ?
Partagez nos pages publiques [Confidentialité](/privacy), [Politique de remboursement](/refund-policy) et [Tokushoho](/legal/tokushoho), et vérifiez l'export JSON dans [Profil](/profile).
$p4_fr_m$),
        ('es', 'zero-data-retention-privacy-architecture-for-developers-es', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_es_t$Arquitectura Zero Data Retention y cumplimiento RGPD para código en producción$p4_es_t$, $p4_es_d$Cómo una pasarela API IA Zero Data Retention protege tu código fuente: qué se registra vs. qué nunca se guarda, exportación JSON RGPD, eliminación propia y Tokushoho.$p4_es_d$, $p4_es_m$## Respuesta rápida

**Una pasarela API de IA con Zero Data Retention (ZDR) transmite prompts y código en memoria sin guardar nunca el contenido en disco, registrando únicamente metadatos mínimos de facturación y seguridad.** Además ofrece exportación JSON RGPD en un clic y eliminación autónoma de la cuenta.

---

## Qué registramos vs. qué nunca almacenamos

| Categoría de datos | ¿Se guarda en la pasarela? | Propósito |
| --- | --- | --- |
| **Prompts, código fuente e instrucciones** | **Nunca se almacena** | Transmisión solo en memoria, cero escritura en disco |
| **Respuestas del modelo, diffs y salidas de herramientas** | **Nunca se almacena** | Enviadas directo al cliente; nunca usadas para entrenamiento |
| **Imágenes y adjuntos multimodales** | **Nunca se almacena** | Reenvío efímero cifrado con TLS |
| **Conteo de tokens y costo USD por llamada** | Registrado | Facturación transparente 1:1 y límites de gasto |
| **ID de modelo, estado HTTP y latencia** | Registrado | Monitoreo de salud y diagnóstico de errores |
| **Hash de clave API y datos de facturación** | Guardado (cifrado/hash) | Autenticación, topes y recibos PDF |

Consulta todos los compromisos en nuestra [Política de Privacidad y Zero Data Retention](/privacy).

---

## Controles RGPD de autoservicio y transparencia comercial

- **Exportación JSON RGPD en un clic:** Descarga un archivo JSON estructurado con tu perfil, metadatos de claves y registros desde [Perfil y Privacidad](/profile).
- **Eliminación autónoma de cuenta:** Borra permanentemente tu cuenta y datos personales directamente en [Perfil](/profile).
- **Transparencia comercial y legal:** Revisa nuestra [Política de Reembolsos](/refund-policy) y la divulgación comercial japonesa en [Tokushoho](/legal/tokushoho).
- **Claves aisladas por entorno:** Controla y revoca accesos al instante en [Claves API](/keys).

---

## Preguntas frecuentes (FAQ)

### ¿Pueden los administradores leer mis prompts o código fuente?
No. Los cuerpos de solicitud y respuesta nunca se guardan en bases de datos ni archivos de log.

### ¿Dónde encuentra mi equipo de seguridad la documentación pública?
En [Privacidad](/privacy), [Política de Reembolsos](/refund-policy) y [Tokushoho](/legal/tokushoho), además de la exportación JSON directa en [Perfil](/profile).
$p4_es_m$),
        ('ko', 'zero-data-retention-privacy-architecture-for-developers-ko', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_ko_t$프로덕션 코드베이스를 위한 제로 데이터 보존(ZDR) 및 GDPR 프라이버시 아키텍처$p4_ko_t$, $p4_ko_d$제로 데이터 보존(ZDR) AI API 게이트웨이가 사내 소스 코드를 보호하는 방식: 기록 항목 vs 비저장 항목 표, GDPR JSON 내보내기, 계정 직접 삭제, 일본 특상법 고지.$p4_ko_d$, $p4_ko_m$## 핵심 요약

**제로 데이터 보존(ZDR) AI API 게이트웨이는 프롬프트와 코드 응답을 디스크에 전혀 저장하지 않고 메모리 스트리밍으로만 중계하며, 과금과 보안에 필요한 최소 메타데이터만 기록합니다.** 원클릭 GDPR JSON 내보내기와 셀프 계정 삭제까지 지원해 프로덕션 개발팀도 안심하고 도입할 수 있습니다.

---

## 기록하는 항목 vs 절대 저장하지 않는 항목

| 데이터 분류 | 게이트웨이 저장 여부 | 목적 |
| --- | --- | --- |
| **프롬프트 텍스트·소스 코드·시스템 지침** | **절대 저장 안 함** | 메모리 스트리밍 전용, 디스크 기록 없음 |
| **모델 응답·코드 Diff·도구 실행 결과** | **절대 저장 안 함** | 클라이언트로 즉시 반환, 학습 활용 없음 |
| **업로드 이미지 및 멀티모달 첨부** | **절대 저장 안 함** | TLS 암호화 구간 일시 전달 전용 |
| **요청별 토큰 수 및 USD 과금액** | 기록함 | 투명한 1:1 정산 및 키별 한도 관리 |
| **모델 ID·HTTP 상태 코드·지연 시간** | 기록함 | 서비스 상태 모니터링 및 장애 분석 |
| **API 키 해시 및 결제 계정 메타데이터** | 저장함(암호화/해시) | 인증, 속도 제한, 영수증 발급 |

전체 보안·개인정보 약관은 [개인정보 및 제로 데이터 보존 정책](/privacy)에서 확인할 수 있습니다.

---

## 셀프 서비스 GDPR 기능과 국제 투명성 준수

- **원클릭 GDPR JSON 데이터 내보내기:** [프로필 및 개인정보 설정](/profile)에서 계정 정보, 키 메타데이터, 사용 및 결제 내역을 JSON으로 즉시 다운로드할 수 있습니다.
- **셀프 서비스 계정 영구 삭제:** 고객지원 문의 없이 [프로필 설정](/profile)에서 즉시 계정과 개인정보를 삭제할 수 있습니다.
- **투명한 환불 및 상거래 고지:** [환불 정책](/refund-policy)과 일본 특정상거래법 고지([Tokushoho](/legal/tokushoho))를 상시 공개합니다.
- **프로젝트별 키 격리:** [API 키 관리](/keys)에서 저장소·CI별로 키를 분리하고 즉시 폐기할 수 있습니다.

---

## 자주 묻는 질문 (FAQ)

### 운영자가 사용자의 Claude Code 또는 Cursor 프롬프트를 볼 수 있나요?
아니요. 프롬프트와 응답 본문은 로그나 데이터베이스에 기록되지 않으므로 누구도 열람할 수 없습니다.

### 사내 보안 검토 시 어떤 문서를 제출하면 되나요?
공개된 [개인정보 정책](/privacy), [환불 정책](/refund-policy), [일본 특상법 고지](/legal/tokushoho) 페이지와 [프로필](/profile)의 GDPR JSON 내보내기 기능을 바로 안내해 주시면 됩니다.
$p4_ko_m$),
        ('pt-BR', 'zero-data-retention-privacy-architecture-for-developers-pt-br', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_pt_br_t$Arquitetura Zero Data Retention e conformidade GDPR para código em produção$p4_pt_br_t$, $p4_pt_br_d$Como um gateway de API de IA Zero Data Retention protege seu código-fonte: tabela do que é registrado vs. nunca armazenado, exportação JSON GDPR, exclusão própria e Tokushoho.$p4_pt_br_d$, $p4_pt_br_m$## Resposta rápida

**Um gateway de API de IA com Zero Data Retention (ZDR) transmite prompts e respostas de código apenas em memória, sem gravar conteúdos em disco, registrando somente metadados mínimos de cobrança e segurança.** Com exportação JSON GDPR em um clique e exclusão autônoma de conta, equipes de engenharia protegem sua propriedade intelectual.

---

## O que registramos vs. o que nunca armazenamos

| Categoria de dados | Armazenado no gateway? | Finalidade |
| --- | --- | --- |
| **Prompts, código-fonte e instruções de sistema** | **Nunca armazenado** | Streaming apenas em memória, zero persistência em disco |
| **Respostas do modelo, diffs e saídas de ferramentas** | **Nunca armazenado** | Devolvido direto ao cliente; jamais usado para treino |
| **Imagens e anexos multimodais** | **Nunca armazenado** | Encaminhamento efêmero com TLS |
| **Contagem de tokens e custo USD por chamada** | Registrado | Cobrança 1:1 transparente e limites de gastos |
| **ID do modelo, status HTTP e latência** | Registrado | Monitoramento de estabilidade e diagnóstico |
| **Hash de chave API e dados de faturamento** | Armazenado (criptografado/hash) | Autenticação, limites e recibos PDF |

Leia todos os detalhes na nossa [Política de Privacidade e Zero Data Retention](/privacy).

---

## Controles GDPR de autoatendimento e conformidade global

- **Exportação JSON GDPR em um clique:** Baixe todo o seu histórico de perfil, metadados de chaves e registros em [Perfil e Privacidade](/profile).
- **Exclusão autônoma da conta:** Remova permanentemente sua conta diretamente em [Perfil](/profile) sem abrir chamados.
- **Transparência comercial:** Consulte nossa [Política de Reembolso](/refund-policy) e a divulgação comercial japonesa em [Tokushoho](/legal/tokushoho).
- **Chaves isoladas por projeto:** Gerencie e revogue acessos instantaneamente em [Chaves de API](/keys).

---

## Perguntas frequentes (FAQ)

### Administradores podem ler meus prompts ou código-fonte?
Não. Prompts e respostas nunca são gravados em logs ou bancos de dados.

### Onde minha equipe de compliance pode verificar a documentação?
Nas páginas públicas de [Privacidade](/privacy), [Política de Reembolso](/refund-policy) e [Tokushoho](/legal/tokushoho), além da exportação JSON em [Perfil](/profile).
$p4_pt_br_m$),
        ('zh', 'zero-data-retention-privacy-architecture-for-developers-zh', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_zh_t$面向生产代码库的零数据保留（ZDR）与 GDPR 隐私安全架构$p4_zh_t$, $p4_zh_d$详解零数据保留（ZDR）AI API 网关如何保护生产源码：记录项与绝不存储项对比表、GDPR JSON 一键导出、自助账号注销及日本特定商业交易法公示。$p4_zh_d$, $p4_zh_m$## 核心结论

**零数据保留（Zero Data Retention, ZDR）AI API 网关仅在内存中流式转发提示词与代码补全结果，绝不将请求正文或响应内容写入磁盘与日志，仅留存计费与安全所需的最小元数据。** 结合一键 GDPR JSON 导出、自助账号删除与公开合规披露，工程团队可以放心在生产代码库中使用前沿 AI 编程工具。

---

## 我们记录什么 vs 我们绝不存储什么

企业安全评审最关注的核心边界如下：

| 数据类别 | 网关是否存储 | 留存目的 |
| --- | --- | --- |
| **提示词正文、源代码与系统指令** | **绝不存储** | 仅内存流式转发，零磁盘持久化 |
| **模型生成结果、代码 Diff 与工具输出** | **绝不存储** | 直接流式返回客户端，不落盘、不用于训练 |
| **上传图片与多模态附件** | **绝不存储** | 仅经由 TLS 加密通道临时转发 |
| **单次请求的 Token 数量与 USD 费用** | 记录 | 1:1 透明账单、预算上限与用量统计 |
| **模型 ID、HTTP 状态码与耗时（ms）** | 记录 | 服务健康监控、异常排查与稳定性追踪 |
| **API Key 哈希与账单账户元数据** | 存储（加密/哈希） | 身份鉴权、速率控制与 PDF 收据生成 |

完整法律承诺请参阅 [隐私与零数据保留政策](/privacy)。

---

## 端到端请求安全与自助 GDPR 合规能力

1. **全程 TLS 加密传输：** 来自 Claude Code、Cursor、Cline、Codex CLI 与后端服务的所有请求均全程 HTTPS/TLS 加密。
2. **最小权限密钥隔离：** 可在 [API 密钥管理](/keys) 按项目、CI 环境或成员独立建 Key 并随时秒级吊销。
3. **一键 GDPR JSON 数据导出：** 在 [个人资料与隐私设置](/profile) 中直接下载结构化 JSON 档案，涵盖资料、密钥元数据、用量与账单记录。
4. **自助永久注销账号：** 无需提交工单等待，随时可在 [个人资料与隐私设置](/profile) 一键完成账号与个人数据清除。
5. **公开商业与退款披露：** 完整规则见 [退款政策](/refund-policy) 与日本 [特定商业交易法公示（Tokushoho）](/legal/tokushoho)。

---

## 常见问题（FAQ）

### 平台管理员能看到我的 Claude Code 或 Cursor 源码对话吗？
不能。因为请求与响应正文从不落库或写入日志，平台任何人员均无法查看你的代码与提示词。

### 安全合规团队如何核验相关声明？
可直接审阅公开的 [隐私与零数据保留政策](/privacy)、[退款政策](/refund-policy) 与 [日本特商法公示](/legal/tokushoho)，并在 [个人资料页](/profile) 实测 GDPR JSON 导出功能。
$p4_zh_m$),
        ('zh-TW', 'zero-data-retention-privacy-architecture-for-developers-zh-tw', 'a3b1fd9ec6250079d0bd3bce619590fe5b2c5efa7fa179bdfd61d7c52bac78f8', $p4_zh_tw_t$面向正式環境程式碼庫的零資料保留（ZDR）與 GDPR 隱私安全架構$p4_zh_tw_t$, $p4_zh_tw_d$解析零資料保留（ZDR）AI API 閘道如何保護企業原始碼：記錄項目與絕不留存項目對照表、GDPR JSON 匯出、自助刪除帳號與日本特商法揭露。$p4_zh_tw_d$, $p4_zh_tw_m$## 核心結論

**零資料保留（Zero Data Retention, ZDR）AI API 閘道僅於記憶體中串流轉發提示詞與程式碼輸出，絕不將請求內容或回應寫入磁碟與日誌，僅保留計費與安全所需的最小中繼資料。** 搭配一鍵 GDPR JSON 匯出與自助帳號刪除機制，工程團隊可安心於正式專案導入 AI 開發工具。

---

## 系統記錄項目 vs 絕不儲存項目

| 資料類別 | 閘道是否儲存 | 保留用途 |
| --- | --- | --- |
| **提示詞內容、原始碼與系統指令** | **絕不儲存** | 僅記憶體串流轉發，零磁碟持久化 |
| **模型回應、程式碼 Diff 與工具輸出** | **絕不儲存** | 直接回傳用戶端，不留存、不用於訓練 |
| **上傳圖片與多模態附件** | **絕不儲存** | 僅透過 TLS 加密通道即時轉送 |
| **單筆請求 Token 數與 USD 費用** | 記錄 | 1:1 透明計費、預算上限與用量統計 |
| **模型 ID、HTTP 狀態碼與延遲（ms）** | 記錄 | 系統健康監控與異常診斷 |
| **API 金鑰雜湊與帳單中繼資料** | 儲存（加密／雜湊） | 身份驗證、限流與 PDF 收據開立 |

完整政策請參閱 [隱私與零資料保留政策](/privacy)。

---

## 端對端安全設計與自助 GDPR 合規

1. **全程 TLS 傳輸加密：** 來自 Claude Code、Cursor、Cline、Codex CLI 及後端服務的流量均受 HTTPS/TLS 保護。
2. **最小權限金鑰隔離：** 於 [API 金鑰管理](/keys) 依專案或 CI 獨立建立金鑰，必要時即時撤銷。
3. **一鍵 GDPR JSON 資料匯出：** 前往 [個人資料與隱私設定](/profile) 即可下載完整 JSON 檔案。
4. **自助永久刪除帳號：** 免等待客服工單，隨時可於 [個人資料設定](/profile) 自行刪除帳號與個人資料。
5. **透明商業與退款揭露：** 詳見 [退款政策](/refund-policy) 與日本 [特定商業交易法揭露（Tokushoho）](/legal/tokushoho)。

---

## 常見問題（FAQ）

### 平台管理員看得到我的 Claude Code 或 Cursor 原始碼嗎？
看不到。提示詞與輸出內文皆不寫入資料庫或日誌，管理員亦無法查閱。

### 企業資安審查可以檢視哪些公開文件？
可直接提供 [隱私政策](/privacy)、[退款政策](/refund-policy) 與 [日本特商法揭露](/legal/tokushoho)，並於 [個人資料頁](/profile) 驗證 GDPR JSON 匯出。
$p4_zh_tw_m$)
    ) AS v(locale, slug, source_hash, title, description, markdown) ON TRUE
    ON CONFLICT DO NOTHING
    RETURNING post_id, locale, slug, title, description, markdown, image_ids
)
INSERT INTO blog_translation_publications (post_id, locale, slug, title, description, markdown, image_ids)
SELECT t.post_id, t.locale, t.slug, t.title, t.description, t.markdown, t.image_ids
FROM inserted_tr t
JOIN inserted_pub pub ON pub.post_id = t.post_id
ON CONFLICT DO NOTHING;

-- Article 5: team-ai-api-billing-budget-caps-and-receipts
WITH inserted_post AS (
    INSERT INTO blog_posts (slug, title, description, markdown, revision, status, locale, updated_at)
    VALUES (
        'team-ai-api-billing-budget-caps-and-receipts',
        $p5_en_t$Team AI API Billing: Shared USD Pools, Per-Member Spend Caps & PDF Receipts$p5_en_t$,
        $p5_en_d$Manage engineering team AI API spend with a shared USD balance pool, per-member spend caps, downloadable PDF VAT/領収書 receipts, Discord/Slack alerts, and Stripe Auto Top-Up.$p5_en_d$,
        $p5_en_m$## Quick Answer

**Engineering teams eliminate fragmented expense reports and surprise AI bills by combining a shared USD balance pool, hard per-member spend caps, downloadable PDF payment receipts (supporting company VAT IDs and Japanese 領収書), Discord/Slack low-balance webhooks, and Stripe Auto Top-Up with a strict monthly cap.** Everything is managed from one self-service console without seat-license lock-in.

---

## Team Billing & Budget Controls Overview

| Capability | Problem Solved | Where to Configure |
| --- | --- | --- |
| **Shared USD Balance Pool** | Eliminates dozens of individual credit card reimbursements | [Teams Workspace](/teams) & [Billing & Top-Up](/purchase) |
| **Per-Member & Per-Key Spend Caps** | Stops a single developer or CI script from draining team funds | [Teams Workspace](/teams) & [API Keys](/keys) |
| **Downloadable PDF Payment Receipts** | Instant accounting proof with company name, VAT ID, or Japanese 領収書 | [Orders & Receipts](/orders) |
| **Discord / Slack Low-Balance Webhooks** | Alerts ops channels before balance drops to zero | [Profile & Alerts](/profile) |
| **Stripe Auto Top-Up + Monthly Cap** | Zero production downtime while guaranteeing a hard monthly ceiling | [Billing & Top-Up](/purchase) |

---

## Step-by-Step Rollout for Engineering Teams

### 1. Create Your Team Workspace & Shared Pool

Open [Teams](/teams), create your organization workspace, and invite engineers by email. Everyone draws from one shared 1:1 USD balance funded via Stripe card or USDT in [Billing & Top-Up](/purchase).

### 2. Assign Per-Member & Per-Tool Spend Caps

Set monthly or total USD caps for each engineer in [Teams](/teams), and encourage developers to create scoped keys in [API Keys](/keys) for Claude Code, Cursor, Cline, or Codex CLI. When a member reaches their cap, only their quota pauses while the rest of the team keeps shipping.

### 3. Wire Discord or Slack Low-Balance Alerts

In [Profile & Alerts](/profile), paste a Discord or Slack incoming webhook URL and choose a USD balance threshold. Your engineering or finance channel receives an instant notification whenever the pool crosses that watermark.

### 4. Enable Stripe Auto Top-Up with a Hard Monthly Ceiling

For production workloads and active coding teams, enable **Stripe Auto Top-Up** in [Billing & Top-Up](/purchase):

- **Trigger threshold:** e.g., automatically top up when balance falls below `$50`.
- **Recharge amount:** e.g., add `$100` using your saved Stripe payment method.
- **Monthly safety cap:** e.g., never auto-charge more than `$500` per calendar month, preventing runaway spend even during unexpected traffic spikes.

### 5. Download Tax-Ready PDF Payment Receipts (VAT & Japanese 領収書)

Finance teams can download formal PDF Payment Receipts for every completed order in [Orders & Receipts](/orders). Add your legal company name, billing address, tax/VAT number, or Japanese recipient formatting (領収書 / 但し書き) so every invoice is audit-ready.

---

## Frequently Asked Questions

### Do we pay per-seat fees for inactive team members?
No. You only pay 1:1 USD for actual token usage across the team—adding or removing engineers in [Teams](/teams) carries zero seat fees.

### What if an engineer leaves the team?
Remove them in [Teams](/teams) or revoke their keys in [API Keys](/keys) for immediate cutoff without disrupting other teammates.

### Where can finance review billing and refund terms?
All completed orders and PDF receipts live in [Orders & Receipts](/orders), and refund eligibility is documented in our [Refund Policy](/refund-policy).
$p5_en_m$,
        1,
        'published',
        'en',
        NOW() - INTERVAL '4 hours'
    )
    ON CONFLICT (slug) DO NOTHING
    RETURNING id, slug, title, description, markdown, revision, locale, updated_at
),
inserted_pub AS (
    INSERT INTO blog_publications (post_id, slug, title, description, markdown, revision, locale, published_at)
    SELECT id, slug, title, description, markdown, revision, locale, updated_at
    FROM inserted_post
    ON CONFLICT DO NOTHING
    RETURNING post_id
),
inserted_tr AS (
    INSERT INTO blog_translations (post_id, locale, slug, source_hash, title, description, markdown, image_ids, state, last_error, attempts)
    SELECT p.id, v.locale, v.slug, v.source_hash, v.title, v.description, v.markdown, '{}'::uuid[], 'ready', '', 0
    FROM inserted_post p
    JOIN (VALUES
        ('ja', 'team-ai-api-billing-budget-caps-and-receipts-ja', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_ja_t$チーム向けAI API課金管理：共有USDプール・メンバー別上限・領収書PDF発行$p5_ja_t$, $p5_ja_d$開発チーム向けAI API予算管理ガイド。共有USD残高プール、メンバー別上限、法人名・登録番号対応の領収書PDF発行、Discord/Slack通知、Stripe自動チャージ上限を解説。$p5_ja_d$, $p5_ja_m$## 結論（Answer First）

**開発チームの AI API 運用は「共有 USD 残高プール」「メンバー別支出上限」「法人宛名・領収書 PDF 発行」「Discord / Slack 低残高 Webhook 通知」「月間上限付き Stripe 自動チャージ」の 5 つを組み合わせることで、立替精算の煩雑さと予期せぬ高額請求を同時に解消できます。** 席数課金なしで全メンバーを安全に一元管理できます。

---

## チーム課金・予算管理機能の一覧

| 機能 | 解決できる課題 | 設定場所 |
| --- | --- | --- |
| **共有 USD 残高プール** | 個人カード立替やバラバラな経費精算を廃止 | [チーム管理](/teams)・[チャージ](/purchase) |
| **メンバー別・キー別 USD 上限** | 1 人の暴走ループでチーム残高が枯渇するのを防止 | [チーム管理](/teams)・[API キー](/keys) |
| **領収書 PDF ダウンロード** | 法人名・税務情報・日本語「領収書」形式の証憑を即時発行 | [注文履歴・領収書](/orders) |
| **Discord / Slack 低残高 Webhook** | 残高切れによる開発停止前にチャンネルへ自動通知 | [プロフィール・通知](/profile) |
| **月間上限付き Stripe 自動チャージ** | 残高不足による停止を防ぎつつ月間支出の上限を厳守 | [チャージ・自動補充](/purchase) |

---

## 開発チーム導入の 5 ステップ

1. **チームワークスペース作成：** [チーム管理](/teams) でワークスペースを作成しメンバーを招待。共有 1:1 USD プールへ [チャージ](/purchase)（カード / USDT）します。
2. **メンバー別・用途別の上限設定：** [チーム管理](/teams) と [API キー管理](/keys) で各エンジニアや CI 用途に USD 上限を設定。上限到達時は該当メンバーのみ停止し他メンバーの業務は継続します。
3. **Discord / Slack 通知連携：** [プロフィール・通知](/profile) に Webhook URL と通知しきい値（USD）を登録し、残高低下を即座に検知。
4. **Stripe 自動チャージ＋月間安全上限：** [チャージ](/purchase) で「残高 $50 未満で $100 補充・月間自動補充上限 $500」のように設定すれば、稼働停止と予算超過を両方防げます。
5. **法人向け領収書 PDF の発行：** 経理担当は [注文履歴・領収書](/orders) から各決済の PDF 領収書をいつでもダウンロード可能です。

---

## よくある質問（FAQ）

### 非アクティブなメンバーにも月額シート課金はかかりますか？
いいえ。シート課金はゼロで、実際に消費されたトークン分のみ 1:1 USD で精算されます。

### 返金や商取引条件はどこで確認できますか？
[返金ポリシー](/refund-policy) および [特定商取引法に基づく表記](/legal/tokushoho) をご確認ください。
$p5_ja_m$),
        ('de', 'team-ai-api-billing-budget-caps-and-receipts-de', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_de_t$Team-Abrechnung für KI-APIs: Gemeinsamer USD-Pool, Limits & USt-Belege (PDF)$p5_de_t$, $p5_de_d$Zentrale KI-API-Abrechnung für Teams: gemeinsamer USD-Pool, Ausgabenlimits je Mitglied, PDF-Belege mit USt-ID, Discord/Slack-Webhooks und Stripe Auto Top-Up mit Monatslimit.$p5_de_d$, $p5_de_m$## Kurzantwort

**Entwicklungsteams vermeiden verstreute Spesenabrechnungen und unkontrollierte KI-Kosten durch einen gemeinsamen USD-Guthabenpool, harte Ausgabenlimits pro Mitglied, herunterladbare PDF-Zahlungsbelege (inkl. Firmenname & USt-ID / japanischer 領収書), Discord-/Slack-Webhooks sowie Stripe Auto Top-Up mit festem Monatslimit.** Es fallen keine laufenden Lizenzgebühren pro Nutzer an.

---

## Überblick über Team-Abrechnung & Kostenkontrolle

| Funktion | Gelöstes Problem | Konfiguration |
| --- | --- | --- |
| **Gemeinsamer USD-Pool** | Schluss mit privaten Kreditkarten und Einzelabrechnungen | [Teams](/teams) & [Guthaben aufladen](/purchase) |
| **Ausgabenlimits pro Mitglied & Schlüssel** | Verhindert, dass ein einzelner Agent-Loop das Budget leert | [Teams](/teams) & [API-Schlüssel](/keys) |
| **PDF-Zahlungsbelege** | Sofort buchhaltungsfertig mit Firma, USt-ID oder 領収書 | [Bestellungen & Belege](/orders) |
| **Discord- & Slack-Webhooks** | Frühwarnung im Ops-Kanal vor niedrigem Kontostand | [Profil & Benachrichtigungen](/profile) |
| **Stripe Auto Top-Up + Monatslimit** | Keine Ausfallzeit bei garantierter monatlicher Obergrenze | [Guthaben aufladen](/purchase) |

---

## Einführung im Engineering-Team in 5 Schritten

1. **Team-Workspace anlegen:** Erstellen Sie Ihren Workspace unter [Teams](/teams), laden Sie Entwickler ein und laden Sie zentral unter [Guthaben aufladen](/purchase) per Karte oder USDT auf.
2. **Budgets pro Mitglied festlegen:** Hinterlegen Sie USD-Limits in [Teams](/teams) und separate Schlüssel unter [API-Schlüssel](/keys).
3. **Discord-/Slack-Alarme aktivieren:** Tragen Sie Ihre Webhook-URL und den USD-Schwellenwert unter [Profil](/profile) ein.
4. **Stripe Auto Top-Up absichern:** Definieren Sie Schwellenwert, Nachladebetrag und ein hartes monatliches Limit unter [Guthaben aufladen](/purchase).
5. **PDF-Belege exportieren:** Laden Sie nach jeder Zahlung revisionssichere PDF-Belege mit Firmen- und USt-Angaben unter [Bestellungen & Belege](/orders) herunter.

---

## Häufig gestellte Fragen (FAQ)

### Zahlen wir feste Sitzplatzgebühren für inaktive Teammitglieder?
Nein. Abgerechnet wird ausschließlich der reale Token-Verbrauch in 1:1 USD.

### Wo findet die Buchhaltung Erstattungsbedingungen?
Alle Belege stehen in [Bestellungen & Belege](/orders); Erstattungsregeln finden Sie in der [Rückerstattungsrichtlinie](/refund-policy).
$p5_de_m$),
        ('fr', 'team-ai-api-billing-budget-caps-and-receipts-fr', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_fr_t$Facturation API IA en équipe : budget partagé, plafonds et reçus PDF TVA$p5_fr_t$, $p5_fr_d$Pilotez le budget API IA de votre équipe tech : solde USD partagé, plafonds par membre, reçus PDF avec TVA ou 領収書, alertes Discord/Slack et Stripe Auto Top-Up plafonné.$p5_fr_d$, $p5_fr_m$## Réponse rapide

**Les équipes d'ingénierie éliminent les notes de frais dispersées et les dérapages budgétaires grâce à un solde USD partagé, des plafonds stricts par membre, des reçus de paiement PDF avec numéro de TVA (ou 領収書 japonais), des webhooks Discord/Slack et le rechargement automatique Stripe avec plafond mensuel.** Zéro coût de licence par siège.

---

## Contrôles de facturation et de budget pour les équipes

| Fonctionnalité | Problème résolu | Accès |
| --- | --- | --- |
| **Solde USD partagé** | Supprime les remboursements de cartes personnelles | [Équipes](/teams) et [Recharge](/purchase) |
| **Plafonds par membre et par clé** | Empêche une boucle d'agent d'épuiser le budget commun | [Équipes](/teams) et [Clés API](/keys) |
| **Reçus de paiement PDF** | Justificatifs comptables immédiats avec raison sociale et TVA | [Commandes & Reçus](/orders) |
| **Webhooks Discord / Slack** | Alerte instantanée avant épuisement du solde | [Profil & Alertes](/profile) |
| **Stripe Auto Top-Up plafonné** | Continuité de service avec limite mensuelle garantie | [Recharge & Facturation](/purchase) |

---

## Déploiement en 5 étapes pour votre équipe

1. **Créez l'espace équipe :** Rendez-vous dans [Équipes](/teams), invitez vos développeurs et alimentez le solde 1:1 USD via [Recharge](/purchase) (carte ou USDT).
2. **Définissez les plafonds individuels :** Attribuez un budget USD par membre dans [Équipes](/teams) et des clés dédiées dans [Clés API](/keys).
3. **Connectez Discord ou Slack :** Configurez votre webhook et le seuil d'alerte dans [Profil](/profile).
4. **Activez Stripe Auto Top-Up avec plafond mensuel :** Choisissez le seuil de déclenchement, le montant de recharge et la limite mensuelle dans [Recharge](/purchase).
5. **Téléchargez vos reçus PDF :** Récupérez chaque reçu avec informations société/TVA dans [Commandes & Reçus](/orders).

---

## Foire aux questions (FAQ)

### Facturez-vous un abonnement par siège pour les membres inactifs ?
Non. Seule la consommation réelle de tokens en USD 1:1 est facturée.

### Où consulter les conditions de remboursement ?
Tous les reçus sont archivés dans [Commandes & Reçus](/orders) et les règles figurent dans la [Politique de remboursement](/refund-policy).
$p5_fr_m$),
        ('es', 'team-ai-api-billing-budget-caps-and-receipts-es', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_es_t$Facturación de API IA para equipos: saldo USD compartido, límites y recibos PDF$p5_es_t$, $p5_es_d$Controla el gasto de API IA de tu equipo con saldo USD compartido, topes por miembro, recibos PDF con NIF/IVA o 領収書, alertas Discord/Slack y Stripe Auto Top-Up con límite mensual.$p5_es_d$, $p5_es_m$## Respuesta rápida

**Los equipos de ingeniería eliminan reembolsos fragmentados y sorpresas de facturación combinando un saldo USD compartido, límites por miembro, recibos de pago en PDF (con datos fiscales/IVA y soporte 領収書), alertas por webhook en Discord/Slack y recarga automática de Stripe con tope mensual.** Todo sin cargos fijos por asiento.

---

## Controles de presupuesto y facturación para equipos

| Capacidad | Problema que resuelve | Dónde configurarlo |
| --- | --- | --- |
| **Saldo USD compartido** | Evita múltiples tarjetas personales y notas de gasto | [Equipos](/teams) y [Recargas](/purchase) |
| **Límites por miembro y clave** | Impide que un script o bucle agote el fondo del equipo | [Equipos](/teams) y [Claves API](/keys) |
| **Recibos de pago en PDF** | Comprobantes listos para contabilidad con empresa e IVA | [Pedidos y Recibos](/orders) |
| **Webhooks Discord / Slack** | Aviso oportuno cuando baja el saldo | [Perfil y Alertas](/profile) |
| **Stripe Auto Top-Up con tope** | Cero interrupciones con límite mensual garantizado | [Recargas](/purchase) |

---

## Despliegue en 5 pasos para equipos de desarrollo

1. **Crea el espacio del equipo:** Abre [Equipos](/teams), invita a tus desarrolladores y recarga saldo 1:1 USD con tarjeta o USDT en [Recargas](/purchase).
2. **Asigna topes por miembro:** Configura límites USD en [Equipos](/teams) y claves separadas en [Claves API](/keys).
3. **Conecta alertas en Discord o Slack:** Agrega tu webhook y umbral USD en [Perfil](/profile).
4. **Activa Stripe Auto Top-Up con techo mensual:** Define umbral, monto de recarga y máximo mensual en [Recargas](/purchase).
5. **Descarga recibos PDF:** Obtén recibos con datos fiscales/IVA de cada pago en [Pedidos y Recibos](/orders).

---

## Preguntas frecuentes (FAQ)

### ¿Se paga licencia mensual por miembros inactivos?
No. Solo pagas por los tokens realmente consumidos en USD 1:1.

### ¿Dónde consulta finanzas los recibos y la política de reembolsos?
Los PDF están en [Pedidos y Recibos](/orders) y las condiciones en la [Política de Reembolsos](/refund-policy).
$p5_es_m$),
        ('ko', 'team-ai-api-billing-budget-caps-and-receipts-ko', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_ko_t$엔지니어링 팀을 위한 AI API 결제 관리: 공유 USD 풀·멤버별 한도·PDF 영수증$p5_ko_t$, $p5_ko_d$공유 USD 잔액 풀, 멤버별 지출 한도, 사업자 VAT·일본어 領収書 PDF 영수증, Discord·Slack 잔액 알림, 월간 상한이 있는 Stripe 자동 충전으로 팀 AI API 비용을 통제하세요.$p5_ko_d$, $p5_ko_m$## 핵심 요약

**엔지니어링 팀은 공유 USD 잔액 풀, 멤버별 지출 상한, 법인 VAT·일본어 영수증(領収書)을 지원하는 PDF 결제 영수증, Discord·Slack 저잔액 웹훅 알림, 월간 상한이 있는 Stripe 자동 충전을 결합해 좌석 구독료 없이 AI API 비용을 완벽히 통제할 수 있습니다.**

---

## 팀 결제 및 예산 통제 핵심 기능

| 기능 | 해결하는 문제 | 설정 메뉴 |
| --- | --- | --- |
| **공유 USD 잔액 풀** | 개인 카드 결제 및 번거로운 경비 정산 제거 | [팀 워크스페이스](/teams) · [충전](/purchase) |
| **멤버별·키별 지출 한도** | 단일 에이전트 루프로 팀 전체 잔액 소진 방지 | [팀 워크스페이스](/teams) · [API 키](/keys) |
| **PDF 결제 영수증 다운로드** | 법인명·세무/VAT 번호·일본어 領収書 즉시 발급 | [주문 및 영수증](/orders) |
| **Discord / Slack 잔액 알림** | 잔액 소진으로 인한 업무 중단 전 즉시 알림 | [프로필 및 알림](/profile) |
| **월간 한도형 Stripe 자동 충전** | 서비스 무중단 운영과 월 예산 상한 동시 보장 | [충전 및 결제](/purchase) |

---

## 팀 도입 5단계 체크리스트

1. **팀 워크스페이스 생성:** [팀 워크스페이스](/teams)에서 조직을 만들고 멤버를 초대해 [충전](/purchase)에서 1:1 USD를 충전합니다.
2. **멤버별 USD 상한 배정:** [팀 워크스페이스](/teams)와 [API 키 관리](/keys)에서 개발자·CI별 한도를 설정합니다.
3. **Discord / Slack 웹훅 연결:** [프로필 및 알림](/profile)에 웹훅 URL과 알림 기준 USD 금액을 등록합니다.
4. **Stripe 자동 충전 + 월 최대 한도 설정:** [충전 및 결제](/purchase)에서 임계치, 자동 충전액, 월간 상한선을 지정합니다.
5. **회계용 PDF 영수증 발급:** [주문 및 영수증](/orders)에서 모든 결제 건의 PDF 영수증을 즉시 다운로드합니다.

---

## 자주 묻는 질문 (FAQ)

### 비활성 팀원에 대해서도 좌석 비용이 청구되나요?
아니요. 좌석당 고정 요금은 전혀 없으며 실제 사용된 토큰만 1:1 USD로 정산됩니다.

### 영수증과 환불 정책은 어디서 확인하나요?
모든 PDF 영수증은 [주문 및 영수증](/orders)에서, 환불 규정은 [환불 정책](/refund-policy)에서 확인할 수 있습니다.
$p5_ko_m$),
        ('pt-BR', 'team-ai-api-billing-budget-caps-and-receipts-pt-br', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_pt_br_t$Cobrança de API de IA para equipes: saldo USD compartilhado, limites e recibos PDF$p5_pt_br_t$, $p5_pt_br_d$Gerencie o orçamento de API de IA da sua equipe com saldo USD compartilhado, limites por membro, recibos PDF com dados fiscais/VAT, alertas Discord/Slack e Stripe Auto Top-Up.$p5_pt_br_d$, $p5_pt_br_m$## Resposta rápida

**Equipes de engenharia eliminam reembolsos fragmentados e faturas inesperadas combinando saldo USD compartilhado, limites rígidos por membro, recibos de pagamento em PDF (com dados da empresa/VAT e 領収書), webhooks no Discord/Slack e Stripe Auto Top-Up com teto mensal.** Sem cobrança fixa por assento.

---

## Visão geral dos controles financeiros para equipes

| Recurso | Problema resolvido | Onde configurar |
| --- | --- | --- |
| **Saldo USD compartilhado** | Acaba com múltiplos cartões pessoais e reembolsos | [Equipes](/teams) e [Recarga](/purchase) |
| **Limites por membro e chave** | Impede que um loop de agente consuma todo o saldo | [Equipes](/teams) e [Chaves de API](/keys) |
| **Recibos de pagamento em PDF** | Comprovantes prontos para contabilidade com CNPJ/VAT | [Pedidos e Recibos](/orders) |
| **Webhooks Discord / Slack** | Alerta imediato antes de o saldo zerar | [Perfil e Alertas](/profile) |
| **Stripe Auto Top-Up com teto** | Continuidade total com limite máximo mensal garantido | [Recarga](/purchase) |

---

## Implantação em 5 passos para equipes

1. **Crie o workspace da equipe:** Acesse [Equipes](/teams), convide os engenheiros e adicione saldo 1:1 USD em [Recarga](/purchase).
2. **Defina tetos por membro:** Configure limites USD em [Equipes](/teams) e chaves isoladas em [Chaves de API](/keys).
3. **Ative alertas Discord ou Slack:** Cadastre a URL do webhook e o limite mínimo de saldo em [Perfil](/profile).
4. **Configure o Stripe Auto Top-Up com limite mensal:** Defina gatilho, valor de recarga e teto mensal em [Recarga](/purchase).
5. **Baixe recibos em PDF:** Obtenha comprovantes fiscais completos em [Pedidos e Recibos](/orders).

---

## Perguntas frequentes (FAQ)

### Há mensalidade por usuário inativo na equipe?
Não. A cobrança é estritamente 1:1 USD pelo consumo real de tokens.

### Onde o financeiro encontra recibos e regras de reembolso?
Os PDFs ficam em [Pedidos e Recibos](/orders) e as regras na nossa [Política de Reembolso](/refund-policy).
$p5_pt_br_m$),
        ('zh', 'team-ai-api-billing-budget-caps-and-receipts-zh', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_zh_t$工程团队 AI API 计费指南：共享 USD 余额池、成员预算上限与 PDF 收据$p5_zh_t$, $p5_zh_d$使用共享 USD 余额池、成员级消费上限、支持企业税号/日本领收书的 PDF 付款收据、Discord/Slack 余额预警与带月上限的 Stripe 自动充值，高效管理团队 AI API 预算。$p5_zh_d$, $p5_zh_m$## 核心结论

**工程团队通过“共享 USD 余额池 + 成员级消费硬上限 + 可下载 PDF 付款收据（支持企业 VAT 税号与日本領収書）+ Discord/Slack 低余额 Webhook 预警 + 带月度封顶的 Stripe 自动充值”，即可彻底告别零散报销与预算失控，且零席位订阅费。**

---

## 团队计费与风控能力一览

| 核心能力 | 解决的团队痛点 | 配置入口 |
| --- | --- | --- |
| **共享 USD 余额池** | 告别多人刷个人卡与繁琐月度报销 | [团队空间](/teams) / [充值](/purchase) |
| **成员级与单 Key 预算上限** | 防止单个成员或 CI 死循环耗尽团队余额 | [团队空间](/teams) / [API 密钥](/keys) |
| **可下载 PDF 付款收据** | 即时获取含企业名称、VAT 税号或日本領収書的正式凭据 | [订单与收据](/orders) |
| **Discord / Slack 低余额 Webhook** | 余额耗尽前自动推送运维与财务群预警 | [个人资料与通知](/profile) |
| **Stripe 自动充值 + 月度封顶** | 保障业务不中断，同时锁定每月最高扣款上限 | [充值与自动续费](/purchase) |

---

## 研发团队 5 步快速落地流程

1. **创建团队共享余额池：** 在 [团队空间](/teams) 创建组织并邀请成员，通过 [充值与账单](/purchase) 使用银行卡或 USDT 按 1:1 USD 统一充值。
2. **分配成员与工具限额：** 在 [团队空间](/teams) 设置每位工程师的消费上限，并结合 [API 密钥管理](/keys) 为 Claude Code、Cursor、Cline 与 Codex CLI 创建独立 Key。
3. **接入 Discord / Slack 预警：** 在 [个人资料与通知](/profile) 填写 Webhook 地址及 USD 预警阈值。
4. **开启带月上限的 Stripe 自动充值：** 在 [充值与账单](/purchase) 设定触发余额、单次补充金额及每月自动充值封顶额度。
5. **一键导出财务 PDF 收据：** 财务人员可随时在 [订单与收据](/orders) 下载每笔已完成订单的正式 PDF 收据。

---

## 常见问题（FAQ）

### 团队中不活跃的成员需要付按月席位费吗？
不需要。全团队仅按实际调用的 Token 消耗 1:1 USD 扣费，增减成员均无席位成本。

### 财务如何核对收据与退款规则？
所有 PDF 付款收据均集中保存在 [订单与收据](/orders)，退款说明请参阅 [退款政策](/refund-policy)。
$p5_zh_m$),
        ('zh-TW', 'team-ai-api-billing-budget-caps-and-receipts-zh-tw', '4496bbb709cde63bb65e0782803720f14534a1732f956014296503efe4a9bf0b', $p5_zh_tw_t$工程團隊 AI API 計費指南：共享 USD 餘額池、成員預算上限與 PDF 收據$p5_zh_tw_t$, $p5_zh_tw_d$運用共享 USD 餘額池、成員消費上限、支援公司稅號與日本領收書的 PDF 收據、Discord/Slack 餘額警示及附月上限的 Stripe 自動儲值，全面控管團隊 AI 預算。$p5_zh_tw_d$, $p5_zh_tw_m$## 核心結論

**工程團隊透過「共享 USD 餘額池 + 成員消費硬上限 + 可下載 PDF 付款收據（支援公司 VAT 稅號與日本領收書）+ Discord/Slack 低餘額 Webhook 警示 + 附月度上限的 Stripe 自動儲值」，即可擺脫零散報帳與超支風險，且完全免席位月費。**

---

## 團隊計費與預算控管功能一覽

| 核心功能 | 解決的團隊痛點 | 設定頁面 |
| --- | --- | --- |
| **共享 USD 餘額池** | 免除個人刷卡代墊與繁複報銷流程 | [團隊空間](/teams)／[儲值](/purchase) |
| **成員與單鑰消費上限** | 防止單一成員或 CI 迴圈耗盡團隊預算 | [團隊空間](/teams)／[API 金鑰](/keys) |
| **可下載 PDF 付款收據** | 即時產出含公司抬頭、稅號或日本領收書的正式憑證 | [訂單與收據](/orders) |
| **Discord / Slack 低餘額 Webhook** | 餘額歸零前自動通報維運與財務頻道 | [個人資料與通知](/profile) |
| **Stripe 自動儲值 + 月度封頂** | 確保服務不斷線，同時鎖定每月自動扣款上限 | [儲值與自動補款](/purchase) |

---

## 研發團隊 5 步驟導入流程

1. **建立團隊共享餘額池：** 於 [團隊空間](/teams) 建立組織並邀請成員，在 [儲值與帳單](/purchase) 以信用卡或 USDT 1:1 USD 儲值。
2. **設定成員與工具預算上限：** 於 [團隊空間](/teams) 指定成員額度，並於 [API 金鑰管理](/keys) 區分 Claude Code、Cursor、Cline 與 Codex CLI 專用金鑰。
3. **串接 Discord / Slack 警示：** 至 [個人資料與通知](/profile) 設定 Webhook URL 與 USD 警示門檻。
4. **啟用附月上限的 Stripe 自動儲值：** 在 [儲值與帳單](/purchase) 設定觸發門檻、補款金額與每月自動儲值天花板。
5. **下載報帳用 PDF 收據：** 財務團隊可隨時在 [訂單與收據](/orders) 下載各筆訂單的正式 PDF 收據。

---

## 常見問題（FAQ）

### 團隊中未使用的成員需要支付月費席位嗎？
不需要。零席位費用，全團隊僅依實際 Token 消耗以 1:1 USD 計費。

### 財務人員從哪裡查看收據與退款條款？
所有 PDF 收據皆集中於 [訂單與收據](/orders)，退款規範請參閱 [退款政策](/refund-policy)。
$p5_zh_tw_m$)
    ) AS v(locale, slug, source_hash, title, description, markdown) ON TRUE
    ON CONFLICT DO NOTHING
    RETURNING post_id, locale, slug, title, description, markdown, image_ids
)
INSERT INTO blog_translation_publications (post_id, locale, slug, title, description, markdown, image_ids)
SELECT t.post_id, t.locale, t.slug, t.title, t.description, t.markdown, t.image_ids
FROM inserted_tr t
JOIN inserted_pub pub ON pub.post_id = t.post_id
ON CONFLICT DO NOTHING;
