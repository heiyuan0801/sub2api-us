package handler

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var easyPayScanPage = template.Must(template.New("easypay-scan").Parse(`<!doctype html>
<html lang="zh-CN"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>正在前往收银台</title></head><body>
<form method="post" action="{{.Action}}" accept-charset="UTF-8">
{{range $name, $values := .Fields}}<input type="hidden" name="{{$name}}" value="{{index $values 0}}">{{end}}
<button type="submit">继续支付</button>
</form>
<script nonce="{{.Nonce}}">document.forms[0].submit()</script>
</body></html>`))

// EasyPayScan hands off the exact signed form to the payment app's browser.
// The button is a fallback for webviews with scripting disabled.
func (h *PaymentHandler) EasyPayScan(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	form, err := h.paymentService.ResolveEasyPayScan(c.Request.Context(), c.Query("q"))
	if err != nil {
		c.String(http.StatusServiceUnavailable, "暂时无法加载支付信息，请稍后再试。")
		return
	}
	if form == nil {
		c.String(http.StatusNotFound, "付款码已失效，请返回订单页面查看支付状态。")
		return
	}
	renderEasyPayScan(c, form)
}

func renderEasyPayScan(c *gin.Context, form *service.EasyPayScanForm) {
	nonce, err := middleware.GenerateNonce()
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Header("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'; script-src 'nonce-"+nonce+"'")
	var page bytes.Buffer
	if err := easyPayScanPage.Execute(&page, struct {
		*service.EasyPayScanForm
		Nonce string
	}{form, nonce}); err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", page.Bytes())
}
