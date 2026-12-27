import QRCode from 'qrcode'

/**
 * Render an unobstructed, high-contrast payment QR code with generous quiet
 * zone (`margin: 4`) and integer pixels-per-module scaling so Alipay, WeChat,
 * and USDT wallets scan reliably across desktop and mobile displays.
 *
 * Brand icons MUST stay outside the QR matrix (never overlaid on top of modules).
 */
export async function renderPaymentQr(canvas: HTMLCanvasElement, payload: string): Promise<void> {
  const scale = 12
  await QRCode.toCanvas(canvas, payload, {
    scale,
    margin: 4,
    errorCorrectionLevel: 'M',
    color: { dark: '#000000', light: '#ffffff' },
  })
  const modules = canvas.width > 0 ? canvas.width / scale : 0
  if (modules > 0) {
    const size = modules * Math.max(1, Math.floor(320 / modules))
    canvas.style.width = `${size}px`
  }
  canvas.style.height = 'auto'
  canvas.style.imageRendering = 'pixelated'
}
