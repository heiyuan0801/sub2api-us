/**
 * Zero-dependency PDF 1.4 Payment Receipt generator & printable HTML fallback.
 *
 * Generates a real, standards-compliant PDF 1.4 Blob using built-in Type1
 * Helvetica / Helvetica-Bold / Courier fonts with WinAnsiEncoding.
 * Also provides a clean HTML print view for full Unicode / CJK script support.
 */

export interface ReceiptPartySeller {
  name: string
  address?: string
  email?: string
  tax_id?: string
  footer_note?: string
}

export interface ReceiptPartyBuyer {
  name: string
  email?: string
  address?: string
  country?: string
  tax_id?: string
}

export interface OrderReceiptData {
  document_title?: string
  receipt_number: string
  issued_at: string
  paid_at?: string | null
  order_id: number
  out_trade_no: string
  order_type: string
  item_description: string
  payment_method: string
  status: string
  currency: string
  pay_amount: number
  credit_amount: number
  bonus_amount?: number
  refund_amount?: number
  seller: ReceiptPartySeller
  buyer: ReceiptPartyBuyer
}

export interface ReceiptPdfLabels {
  locale?: string
  documentTitle?: string
  receiptNumber?: string
  issuedDate?: string
  paidDate?: string
  status?: string
  billTo?: string
  paymentDetails?: string
  orderId?: string
  reference?: string
  paymentMethod?: string
  currency?: string
  taxId?: string
  description?: string
  type?: string
  creditUsd?: string
  amountPaid?: string
  bonusCredit?: string
  refunded?: string
  totalPaid?: string
  creditIssued?: string
  netPaid?: string
  nonTaxInvoiceNotice?: string
}

const DEFAULT_LABELS: Required<ReceiptPdfLabels> = {
  locale: 'en',
  documentTitle: 'Payment Receipt',
  receiptNumber: 'Receipt No.',
  issuedDate: 'Issued',
  paidDate: 'Paid',
  status: 'Status',
  billTo: 'BILL TO',
  paymentDetails: 'PAYMENT DETAILS',
  orderId: 'Order ID',
  reference: 'Reference',
  paymentMethod: 'Method',
  currency: 'Currency',
  taxId: 'Tax / VAT ID',
  description: 'Description',
  type: 'Type',
  creditUsd: 'Credit (USD)',
  amountPaid: 'Amount Paid',
  bonusCredit: 'Promotional Bonus Credit',
  refunded: 'Refunded Amount',
  totalPaid: 'Total Paid',
  creditIssued: 'API Credit Issued',
  netPaid: 'Net Paid',
  nonTaxInvoiceNotice:
    'This Payment Receipt confirms payment received for prepaid API credits. It is not a VAT or tax invoice.',
}

const WIN_ANSI_EXTRAS: Record<number, number> = {
  0x20ac: 0x80, // €
  0x201a: 0x82, // ‚
  0x0192: 0x83, // ƒ
  0x201e: 0x84, // „
  0x2026: 0x85, // …
  0x2020: 0x86, // †
  0x2021: 0x87, // ‡
  0x02c6: 0x88, // ˆ
  0x2030: 0x89, // ‰
  0x0160: 0x8a, // Š
  0x2039: 0x8b, // ‹
  0x0152: 0x8c, // Œ
  0x017d: 0x8e, // Ž
  0x2018: 0x91, // ‘
  0x2019: 0x92, // ’
  0x201c: 0x93, // “
  0x201d: 0x94, // ”
  0x2022: 0x95, // •
  0x2013: 0x96, // –
  0x2014: 0x97, // —
  0x02dc: 0x98, // ˜
  0x2122: 0x99, // ™
  0x0161: 0x9a, // š
  0x203a: 0x9b, // ›
  0x0153: 0x9c, // œ
  0x017e: 0x9e, // ž
  0x0178: 0x9f, // Ÿ
}

function canEncodeWinAnsi(ch: string): boolean {
  const code = ch.charCodeAt(0)
  if (code === 0x09 || code === 0x0a || code === 0x0d) return true
  if (code >= 0x20 && code <= 0x7e) return true
  if (code >= 0xa0 && code <= 0xff) return true
  return code in WIN_ANSI_EXTRAS
}

/**
 * Returns true if any displayed field in the receipt contains characters
 * outside WinAnsiEncoding (e.g. CJK, Cyrillic, Arabic), indicating the
 * browser print/Save-as-PDF fallback will render those characters best.
 */
export function hasNonLatinReceiptContent(receipt: OrderReceiptData): boolean {
  const fields = [
    receipt.document_title,
    receipt.receipt_number,
    receipt.item_description,
    receipt.payment_method,
    receipt.seller.name,
    receipt.seller.address,
    receipt.seller.email,
    receipt.seller.tax_id,
    receipt.seller.footer_note,
    receipt.buyer.name,
    receipt.buyer.email,
    receipt.buyer.address,
    receipt.buyer.country,
    receipt.buyer.tax_id,
  ]

  for (const field of fields) {
    if (!field) continue
    for (const ch of field) {
      if (!canEncodeWinAnsi(ch)) {
        return true
      }
    }
  }
  return false
}

/**
 * Encode a JS string into a PDF literal string using WinAnsiEncoding bytes,
 * escaping \, (, ), and non-ASCII bytes via octal escapes (\ddd) so the PDF
 * content stream stays pure 7-bit ASCII and byte-accurate.
 */
function encodePdfText(input: string): string {
  let out = '('
  for (const ch of input) {
    const code = ch.charCodeAt(0)
    let byte: number | undefined
    if (code >= 0x20 && code <= 0x7e) {
      byte = code
    } else if (code >= 0xa0 && code <= 0xff) {
      byte = code
    } else if (code in WIN_ANSI_EXTRAS) {
      byte = WIN_ANSI_EXTRAS[code]
    } else if (code === 0x09 || code === 0x0a || code === 0x0d) {
      byte = 0x20
    } else {
      byte = 0x3f // '?' fallback for non-WinAnsi glyphs
    }

    if (byte === 0x28 || byte === 0x29 || byte === 0x5c) {
      out += '\\' + String.fromCharCode(byte)
    } else if (byte >= 0x20 && byte <= 0x7e) {
      out += String.fromCharCode(byte)
    } else {
      out += '\\' + byte.toString(8).padStart(3, '0')
    }
  }
  out += ')'
  return out
}

function formatMoney(amount: number, currency: string): string {
  const safeAmount = Number.isFinite(amount) ? amount : 0
  const cur = (currency || 'USD').trim().toUpperCase()
  const sign = safeAmount < 0 ? '-' : ''
  const abs = Math.abs(safeAmount).toFixed(2)
  if (cur === 'USD') return `${sign}$${abs} USD`
  if (cur === 'EUR') return `${sign}EUR ${abs}`
  if (cur === 'GBP') return `${sign}GBP ${abs}`
  if (cur === 'CNY' || cur === 'RMB') return `${sign}CNY ${abs}`
  return `${sign}${abs} ${cur}`
}

function formatUsd(amount: number): string {
  const safeAmount = Number.isFinite(amount) ? amount : 0
  const sign = safeAmount < 0 ? '-' : ''
  return `${sign}$${Math.abs(safeAmount).toFixed(2)}`
}

function formatReceiptDate(value?: string | null): string {
  if (!value) return '-'
  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime())) return value
  const y = parsed.getUTCFullYear()
  const m = String(parsed.getUTCMonth() + 1).padStart(2, '0')
  const d = String(parsed.getUTCDate()).padStart(2, '0')
  const hh = String(parsed.getUTCHours()).padStart(2, '0')
  const mm = String(parsed.getUTCMinutes()).padStart(2, '0')
  return `${y}-${m}-${d} ${hh}:${mm} UTC`
}

function wrapText(text: string, maxChars: number): string[] {
  const normalized = text.replace(/\r\n/g, '\n').trim()
  if (!normalized) return []
  const lines: string[] = []
  for (const rawLine of normalized.split('\n')) {
    const trimmed = rawLine.trim()
    if (!trimmed) continue
    if (trimmed.length <= maxChars) {
      lines.push(trimmed)
      continue
    }
    const words = trimmed.split(/\s+/)
    let current = ''
    for (const word of words) {
      if (!current) {
        if (word.length > maxChars) {
          for (let i = 0; i < word.length; i += maxChars) {
            lines.push(word.slice(i, i + maxChars))
          }
        } else {
          current = word
        }
      } else if (current.length + 1 + word.length <= maxChars) {
        current += ' ' + word
      } else {
        lines.push(current)
        if (word.length > maxChars) {
          for (let i = 0; i < word.length; i += maxChars) {
            lines.push(word.slice(i, i + maxChars))
          }
          current = ''
        } else {
          current = word
        }
      }
    }
    if (current) lines.push(current)
  }
  return lines
}

function formatStatusLabel(status: string): string {
  const clean = (status || 'PAID').replace(/_/g, ' ').trim().toUpperCase()
  return clean || 'PAID'
}

function formatMethodLabel(method: string): string {
  const raw = (method || '').trim()
  if (!raw) return 'Online Payment'
  const lower = raw.toLowerCase()
  if (lower === 'stripe') return 'Stripe'
  if (lower === 'airwallex') return 'Airwallex'
  if (lower === 'bepusdt_local') return 'USDT (On-chain)'
  if (lower === 'bepusdt') return 'USDT (Crypto)'
  if (lower === 'waffo') return 'Waffo Pancake'
  if (lower === 'alipay' || lower === 'alipay_direct') return 'Alipay'
  if (lower === 'wxpay' || lower === 'wxpay_direct') return 'WeChat Pay'
  if (lower === 'easypay') return 'EasyPay'
  return raw
}

function formatOrderTypeLabel(orderType: string): string {
  const lower = (orderType || '').trim().toLowerCase()
  if (lower === 'balance') return 'Balance Top-up'
  if (lower === 'subscription') return 'Subscription'
  return orderType || 'API Credit'
}

/**
 * Approximate width of Helvetica string in points for right-alignment.
 */
function approxHelveticaWidth(text: string, fontSize: number, bold = false): number {
  let units = 0
  for (const ch of text) {
    if ('ilI.,:;!| '.includes(ch)) units += 0.28
    else if ('fjt()-/[]'.includes(ch)) units += 0.34
    else if ('mwMW@%'.includes(ch)) units += 0.82
    else if (ch >= 'A' && ch <= 'Z') units += 0.66
    else units += 0.54
  }
  return units * fontSize * (bold ? 1.04 : 1)
}

/**
 * Generates raw PDF 1.4 bytes for a Payment Receipt.
 */
export function buildReceiptPdfBytes(
  receipt: OrderReceiptData,
  customLabels: ReceiptPdfLabels = {}
): Uint8Array {
  const labels = { ...DEFAULT_LABELS, ...customLabels }
  const docTitle = (receipt.document_title || labels.documentTitle || 'Payment Receipt').trim()

  // US Letter (612 x 792 pt)
  const pageWidth = 612
  const pageHeight = 792
  const marginX = 48
  const contentWidth = pageWidth - marginX * 2
  const rightEdge = pageWidth - marginX

  const ops: string[] = []

  const setFillRgb = (r: number, g: number, b: number) => {
    ops.push(`${r.toFixed(3)} ${g.toFixed(3)} ${b.toFixed(3)} rg`)
  }
  const setStrokeRgb = (r: number, g: number, b: number) => {
    ops.push(`${r.toFixed(3)} ${g.toFixed(3)} ${b.toFixed(3)} RG`)
  }
  const drawRect = (x: number, y: number, w: number, h: number, fill = true, stroke = false) => {
    const mode = fill && stroke ? 'B' : fill ? 'f' : 'S'
    ops.push(`${x.toFixed(2)} ${y.toFixed(2)} ${w.toFixed(2)} ${h.toFixed(2)} re ${mode}`)
  }
  const drawLine = (x1: number, y1: number, x2: number, y2: number, width = 0.75) => {
    ops.push(`${width.toFixed(2)} w ${x1.toFixed(2)} ${y1.toFixed(2)} m ${x2.toFixed(2)} ${y2.toFixed(2)} l S`)
  }
  const drawText = (
    text: string,
    x: number,
    y: number,
    size: number,
    font: 'F1' | 'F2' | 'F3' = 'F1'
  ) => {
    ops.push(`BT /${font} ${size.toFixed(1)} Tf 1 0 0 1 ${x.toFixed(2)} ${y.toFixed(2)} Tm ${encodePdfText(text)} Tj ET`)
  }
  const drawRightText = (
    text: string,
    rightX: number,
    y: number,
    size: number,
    font: 'F1' | 'F2' | 'F3' = 'F1'
  ) => {
    const width = approxHelveticaWidth(text, size, font === 'F2')
    drawText(text, Math.max(marginX, rightX - width), y, size, font)
  }

  // Top accent bar
  setFillRgb(0.184, 0.388, 0.812) // #2f63cf
  drawRect(0, pageHeight - 8, pageWidth, 8, true, false)

  // Header left: Seller / Brand info
  let leftY = pageHeight - 48
  const sellerName = (receipt.seller.name || 'API Service Provider').trim()
  setFillRgb(0.06, 0.09, 0.16) // #0F172A
  drawText(sellerName, marginX, leftY, 18, 'F2')
  leftY -= 18

  setFillRgb(0.35, 0.41, 0.50) // #596980
  for (const line of wrapText(receipt.seller.address || '', 44).slice(0, 4)) {
    drawText(line, marginX, leftY, 9.5, 'F1')
    leftY -= 13
  }
  if (receipt.seller.email?.trim()) {
    drawText(receipt.seller.email.trim(), marginX, leftY, 9.5, 'F1')
    leftY -= 13
  }
  if (receipt.seller.tax_id?.trim()) {
    drawText(`${labels.taxId}: ${receipt.seller.tax_id.trim()}`, marginX, leftY, 9.5, 'F1')
    leftY -= 13
  }

  // Header right: Document title & receipt metadata
  let rightY = pageHeight - 46
  setFillRgb(0.06, 0.09, 0.16)
  drawRightText(docTitle.toUpperCase(), rightEdge, rightY, 16, 'F2')
  rightY -= 18

  // Status badge
  const statusText = formatStatusLabel(receipt.status)
  const isRefund = statusText.includes('REFUND')
  if (isRefund) {
    setFillRgb(0.996, 0.949, 0.949)
  } else {
    setFillRgb(0.925, 0.992, 0.961)
  }
  const badgeWidth = Math.max(54, approxHelveticaWidth(statusText, 8.5, true) + 16)
  drawRect(rightEdge - badgeWidth, rightY - 4, badgeWidth, 16, true, false)
  if (isRefund) {
    setFillRgb(0.72, 0.15, 0.15)
  } else {
    setFillRgb(0.02, 0.47, 0.34)
  }
  drawRightText(statusText, rightEdge - 8, rightY + 1, 8.5, 'F2')
  rightY -= 20

  setFillRgb(0.35, 0.41, 0.50)
  drawRightText(`${labels.receiptNumber}: ${receipt.receipt_number}`, rightEdge, rightY, 9.5, 'F1')
  rightY -= 13
  drawRightText(`${labels.issuedDate}: ${formatReceiptDate(receipt.issued_at)}`, rightEdge, rightY, 9.5, 'F1')
  rightY -= 13
  if (receipt.paid_at) {
    drawRightText(`${labels.paidDate}: ${formatReceiptDate(receipt.paid_at)}`, rightEdge, rightY, 9.5, 'F1')
    rightY -= 13
  }

  // Divider line below header
  let y = Math.min(leftY, rightY) - 12
  setStrokeRgb(0.87, 0.90, 0.94)
  drawLine(marginX, y, rightEdge, y, 0.8)
  y -= 24

  // Two-column section: Bill To (left) & Payment Details (right)
  const colMidX = marginX + contentWidth * 0.54
  setFillRgb(0.45, 0.51, 0.60)
  drawText(labels.billTo, marginX, y, 8.5, 'F2')
  drawText(labels.paymentDetails, colMidX, y, 8.5, 'F2')
  y -= 16

  let buyerY = y
  const buyerName = (receipt.buyer.name || receipt.buyer.email || 'Customer').trim()
  setFillRgb(0.06, 0.09, 0.16)
  drawText(buyerName, marginX, buyerY, 11, 'F2')
  buyerY -= 15

  setFillRgb(0.28, 0.34, 0.42)
  if (receipt.buyer.email?.trim() && receipt.buyer.email.trim() !== buyerName) {
    drawText(receipt.buyer.email.trim(), marginX, buyerY, 9.5, 'F1')
    buyerY -= 13
  }
  for (const line of wrapText(receipt.buyer.address || '', 42).slice(0, 4)) {
    drawText(line, marginX, buyerY, 9.5, 'F1')
    buyerY -= 13
  }
  if (receipt.buyer.country?.trim()) {
    drawText(receipt.buyer.country.trim(), marginX, buyerY, 9.5, 'F1')
    buyerY -= 13
  }
  if (receipt.buyer.tax_id?.trim()) {
    drawText(`${labels.taxId}: ${receipt.buyer.tax_id.trim()}`, marginX, buyerY, 9.5, 'F1')
    buyerY -= 13
  }

  let detailsY = y
  const detailRows: [string, string][] = [
    [labels.orderId, `#${receipt.order_id}`],
    [labels.reference, receipt.out_trade_no || '-'],
    [labels.paymentMethod, formatMethodLabel(receipt.payment_method)],
    [labels.currency, (receipt.currency || 'USD').toUpperCase()],
  ]
  for (const [k, v] of detailRows) {
    setFillRgb(0.45, 0.51, 0.60)
    drawText(k, colMidX, detailsY, 9.5, 'F1')
    setFillRgb(0.06, 0.09, 0.16)
    const truncated = v.length > 28 ? `${v.slice(0, 27)}...` : v
    drawRightText(truncated, rightEdge, detailsY, 9.5, 'F2')
    detailsY -= 14
  }

  // Line items table
  y = Math.min(buyerY, detailsY) - 22
  const tableHeaderH = 26
  setFillRgb(0.95, 0.965, 0.985)
  drawRect(marginX, y - tableHeaderH, contentWidth, tableHeaderH, true, false)
  setStrokeRgb(0.85, 0.88, 0.93)
  drawLine(marginX, y, rightEdge, y, 0.75)
  drawLine(marginX, y - tableHeaderH, rightEdge, y - tableHeaderH, 0.75)

  const colDescX = marginX + 10
  const colTypeX = marginX + 245
  const colCreditRightX = marginX + 405
  const colAmountRightX = rightEdge - 10

  setFillRgb(0.28, 0.34, 0.42)
  const headerTextY = y - 16.5
  drawText(labels.description, colDescX, headerTextY, 9, 'F2')
  drawText(labels.type, colTypeX, headerTextY, 9, 'F2')
  drawRightText(labels.creditUsd, colCreditRightX, headerTextY, 9, 'F2')
  drawRightText(labels.amountPaid, colAmountRightX, headerTextY, 9, 'F2')
  y -= tableHeaderH

  const drawItemRow = (
    description: string,
    typeText: string,
    creditText: string,
    amountText: string,
    accent: 'normal' | 'bonus' | 'refund' = 'normal'
  ) => {
    const descLines = wrapText(description, 38).slice(0, 3)
    const rowHeight = Math.max(28, descLines.length * 13 + 14)
    const firstLineY = y - 17

    setFillRgb(0.06, 0.09, 0.16)
    descLines.forEach((line, idx) => {
      drawText(line, colDescX, firstLineY - idx * 13, 9.5, idx === 0 ? 'F2' : 'F1')
    })

    setFillRgb(0.35, 0.41, 0.50)
    drawText(typeText, colTypeX, firstLineY, 9.5, 'F1')

    if (accent === 'bonus') {
      setFillRgb(0.02, 0.47, 0.34)
    } else if (accent === 'refund') {
      setFillRgb(0.72, 0.15, 0.15)
    } else {
      setFillRgb(0.06, 0.09, 0.16)
    }
    drawRightText(creditText, colCreditRightX, firstLineY, 9.5, 'F1')
    drawRightText(amountText, colAmountRightX, firstLineY, 9.5, 'F2')

    y -= rowHeight
    setStrokeRgb(0.90, 0.92, 0.95)
    drawLine(marginX, y, rightEdge, y, 0.6)
  }

  const baseCredit = Math.max(0, receipt.credit_amount - (receipt.bonus_amount || 0))
  drawItemRow(
    receipt.item_description || `${sellerName} API Credit Top-up`,
    formatOrderTypeLabel(receipt.order_type),
    formatUsd(receipt.bonus_amount && receipt.bonus_amount > 0 ? baseCredit : receipt.credit_amount),
    formatMoney(receipt.pay_amount, receipt.currency),
    'normal'
  )

  if (receipt.bonus_amount && receipt.bonus_amount > 0) {
    drawItemRow(
      labels.bonusCredit,
      'Bonus',
      `+${formatUsd(receipt.bonus_amount)}`,
      formatMoney(0, receipt.currency),
      'bonus'
    )
  }

  if (receipt.refund_amount && receipt.refund_amount > 0) {
    drawItemRow(
      labels.refunded,
      'Refund',
      '-',
      formatMoney(-receipt.refund_amount, receipt.currency),
      'refund'
    )
  }

  // Totals block (right aligned)
  y -= 20
  const totalsLeftX = marginX + contentWidth * 0.54
  const drawTotalRow = (label: string, value: string, bold = false, highlight = false) => {
    if (highlight) {
      setFillRgb(0.95, 0.965, 0.985)
      drawRect(totalsLeftX - 8, y - 7, rightEdge - totalsLeftX + 8, 22, true, false)
    }
    setFillRgb(bold ? 0.06 : 0.35, bold ? 0.09 : 0.41, bold ? 0.16 : 0.50)
    drawText(label, totalsLeftX, y, bold ? 10.5 : 9.5, bold ? 'F2' : 'F1')
    setFillRgb(0.06, 0.09, 0.16)
    drawRightText(value, rightEdge - 6, y, bold ? 11 : 9.5, bold ? 'F2' : 'F1')
    y -= bold ? 22 : 16
  }

  drawTotalRow(labels.creditIssued, `${formatUsd(receipt.credit_amount)} USD`)
  drawTotalRow(labels.totalPaid, formatMoney(receipt.pay_amount, receipt.currency))
  if (receipt.refund_amount && receipt.refund_amount > 0) {
    drawTotalRow(labels.refunded, formatMoney(-receipt.refund_amount, receipt.currency))
    const netAmount = Math.max(0, receipt.pay_amount - receipt.refund_amount)
    drawTotalRow(labels.netPaid, formatMoney(netAmount, receipt.currency), true, true)
  } else {
    drawTotalRow(labels.netPaid, formatMoney(receipt.pay_amount, receipt.currency), true, true)
  }

  // Footer compliance notice & optional merchant note
  const noticeLines = wrapText(labels.nonTaxInvoiceNotice, 86)
  const sellerNoteLines = wrapText(receipt.seller.footer_note || '', 86).slice(0, 4)
  const totalFooterLines = noticeLines.length + (sellerNoteLines.length > 0 ? sellerNoteLines.length + 1 : 0)
  const boxHeight = Math.max(40, totalFooterLines * 12.5 + 18)
  const footerBoxY = Math.max(46, Math.min(y - boxHeight - 20, 120))

  setFillRgb(0.97, 0.98, 0.99)
  setStrokeRgb(0.87, 0.90, 0.94)
  drawRect(marginX, footerBoxY, contentWidth, boxHeight, true, true)

  let noteY = footerBoxY + boxHeight - 16
  setFillRgb(0.35, 0.41, 0.50)
  for (const line of noticeLines) {
    drawText(line, marginX + 12, noteY, 8.5, 'F1')
    noteY -= 12.5
  }
  if (sellerNoteLines.length > 0) {
    noteY -= 4
    setFillRgb(0.22, 0.27, 0.34)
    for (const line of sellerNoteLines) {
      drawText(line, marginX + 12, noteY, 8.5, 'F1')
      noteY -= 12.5
    }
  }

  const streamContent = ops.join('\n') + '\n'
  const encoder = new TextEncoder()
  const streamBytes = encoder.encode(streamContent)

  // Assemble PDF 1.4 objects with accurate byte offsets
  const objects: string[] = [
    '1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n',
    '2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n',
    `3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${pageWidth} ${pageHeight}] /Resources << /Font << /F1 4 0 R /F2 5 0 R /F3 6 0 R >> >> /Contents 7 0 R >>\nendobj\n`,
    '4 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>\nendobj\n',
    '5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>\nendobj\n',
    '6 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>\nendobj\n',
    `7 0 obj\n<< /Length ${streamBytes.length} >>\nstream\n${streamContent}endstream\nendobj\n`,
  ]

  const header = '%PDF-1.4\n%\xE2\xE3\xCF\xD3\n'
  const chunks: Uint8Array[] = []
  const headerBytes = encoder.encode(header)
  chunks.push(headerBytes)

  let offset = headerBytes.length
  const offsets: number[] = [0]

  for (const obj of objects) {
    offsets.push(offset)
    const bytes = encoder.encode(obj)
    chunks.push(bytes)
    offset += bytes.length
  }

  const xrefStart = offset
  const xrefLines = [`xref\n0 ${objects.length + 1}\n`, '0000000000 65535 f \n']
  for (let i = 1; i <= objects.length; i++) {
    xrefLines.push(`${String(offsets[i]).padStart(10, '0')} 00000 n \n`)
  }
  const trailer =
    `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\n` +
    `startxref\n${xrefStart}\n%%EOF\n`

  chunks.push(encoder.encode(xrefLines.join('') + trailer))

  const totalLength = chunks.reduce((sum, chunk) => sum + chunk.length, 0)
  const output = new Uint8Array(totalLength)
  let pos = 0
  for (const chunk of chunks) {
    output.set(chunk, pos)
    pos += chunk.length
  }
  return output
}

/**
 * Creates a downloadable PDF Blob for the given receipt data.
 */
export function generateReceiptPdfBlob(
  receipt: OrderReceiptData,
  labels: ReceiptPdfLabels = {}
): Blob {
  const bytes = buildReceiptPdfBytes(receipt, labels)
  const copy = new Uint8Array(bytes.byteLength)
  copy.set(bytes)
  return new Blob([copy.buffer], { type: 'application/pdf' })
}

/**
 * Triggers a direct browser download of the generated PDF Payment Receipt.
 */
export function downloadReceiptPdf(
  receipt: OrderReceiptData,
  labels: ReceiptPdfLabels = {}
): void {
  const blob = generateReceiptPdfBlob(receipt, labels)
  const url = URL.createObjectURL(blob)
  const safeName = (receipt.receipt_number || `receipt-${receipt.order_id}`)
    .replace(/[^a-zA-Z0-9._-]/g, '_')
  const link = document.createElement('a')
  link.href = url
  link.download = `${safeName}.pdf`
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

/**
 * Builds a clean, XSS-safe printable HTML document for browser Print / Save as PDF,
 * supporting full Unicode / CJK scripts cleanly.
 * When `customLabels.locale` is Japanese (`ja`), renders an authentic Japanese 領収書 layout.
 */
export function buildPrintableReceiptHtml(
  receipt: OrderReceiptData,
  customLabels: ReceiptPdfLabels = {}
): string {
  const isJapanese = (customLabels.locale || '').trim().toLowerCase().startsWith('ja')
  if (isJapanese) {
    return buildJapaneseRyoshushoHtml(receipt)
  }

  const labels = { ...DEFAULT_LABELS, ...customLabels }
  const docTitle = escapeHtml((receipt.document_title || labels.documentTitle || 'Payment Receipt').trim())
  const sellerName = escapeHtml((receipt.seller.name || 'API Service Provider').trim())
  const sellerAddress = escapeHtml(receipt.seller.address || '').replace(/\n/g, '<br />')
  const sellerEmail = escapeHtml(receipt.seller.email || '')
  const sellerTaxId = escapeHtml(receipt.seller.tax_id || '')
  const sellerFooter = escapeHtml(receipt.seller.footer_note || '').replace(/\n/g, '<br />')

  const buyerName = escapeHtml((receipt.buyer.name || receipt.buyer.email || 'Customer').trim())
  const buyerEmail = escapeHtml(receipt.buyer.email || '')
  const buyerAddress = escapeHtml(receipt.buyer.address || '').replace(/\n/g, '<br />')
  const buyerCountry = escapeHtml(receipt.buyer.country || '')
  const buyerTaxId = escapeHtml(receipt.buyer.tax_id || '')

  const statusText = escapeHtml(formatStatusLabel(receipt.status))
  const isRefund = statusText.includes('REFUND')
  const baseCredit = Math.max(0, receipt.credit_amount - (receipt.bonus_amount || 0))
  const netPaid = Math.max(0, receipt.pay_amount - (receipt.refund_amount || 0))

  const bonusRow =
    receipt.bonus_amount && receipt.bonus_amount > 0
      ? `<tr>
          <td><strong>${escapeHtml(labels.bonusCredit)}</strong></td>
          <td>Bonus</td>
          <td class="num green">+${escapeHtml(formatUsd(receipt.bonus_amount))}</td>
          <td class="num">${escapeHtml(formatMoney(0, receipt.currency))}</td>
        </tr>`
      : ''

  const refundRow =
    receipt.refund_amount && receipt.refund_amount > 0
      ? `<tr>
          <td><strong>${escapeHtml(labels.refunded)}</strong></td>
          <td>Refund</td>
          <td class="num">-</td>
          <td class="num red">${escapeHtml(formatMoney(-receipt.refund_amount, receipt.currency))}</td>
        </tr>`
      : ''

  const refundTotalRow =
    receipt.refund_amount && receipt.refund_amount > 0
      ? `<div class="total-row"><span>${escapeHtml(labels.refunded)}</span><span>${escapeHtml(formatMoney(-receipt.refund_amount, receipt.currency))}</span></div>`
      : ''

  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>${docTitle} - ${escapeHtml(receipt.receipt_number)}</title>
  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 32px;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Noto Sans", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
      color: #0f172a;
      background: #f8fafc;
    }
    .sheet {
      max-width: 780px;
      margin: 0 auto;
      background: #ffffff;
      border: 1px solid #e2e8f0;
      border-top: 6px solid #2f63cf;
      border-radius: 10px;
      padding: 36px 40px;
    }
    .header {
      display: flex;
      justify-content: space-between;
      gap: 24px;
      padding-bottom: 22px;
      border-bottom: 1px solid #e2e8f0;
    }
    .seller-name { font-size: 22px; font-weight: 700; margin: 0 0 6px; }
    .muted { color: #64748b; font-size: 13px; line-height: 1.55; margin: 2px 0; }
    .right { text-align: right; }
    .doc-title { font-size: 20px; font-weight: 700; letter-spacing: 0.04em; text-transform: uppercase; margin: 0 0 8px; }
    .badge {
      display: inline-block;
      padding: 3px 10px;
      border-radius: 999px;
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.04em;
      background: ${isRefund ? '#fef2f2' : '#ecfdf5'};
      color: ${isRefund ? '#b91c1c' : '#047857'};
      margin-bottom: 8px;
    }
    .grid {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 28px;
      margin: 24px 0;
    }
    .section-label {
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.06em;
      text-transform: uppercase;
      color: #64748b;
      margin: 0 0 8px;
    }
    .buyer-name { font-size: 15px; font-weight: 600; margin: 0 0 4px; }
    .detail-row {
      display: flex;
      justify-content: space-between;
      gap: 12px;
      font-size: 13px;
      margin-bottom: 6px;
    }
    .detail-row span:first-child { color: #64748b; }
    .detail-row span:last-child { font-weight: 600; word-break: break-all; text-align: right; }
    table { width: 100%; border-collapse: collapse; margin-top: 8px; }
    th {
      text-align: left;
      font-size: 12px;
      font-weight: 600;
      color: #475569;
      background: #f1f5f9;
      padding: 10px 12px;
      border-top: 1px solid #cbd5e1;
      border-bottom: 1px solid #cbd5e1;
    }
    td {
      font-size: 13px;
      padding: 12px;
      border-bottom: 1px solid #e2e8f0;
      vertical-align: top;
    }
    .num { text-align: right; white-space: nowrap; }
    .green { color: #047857; }
    .red { color: #b91c1c; }
    .totals {
      margin-top: 20px;
      margin-left: auto;
      width: 300px;
    }
    .total-row {
      display: flex;
      justify-content: space-between;
      font-size: 13px;
      padding: 5px 8px;
      color: #475569;
    }
    .total-row.net {
      margin-top: 4px;
      background: #f1f5f9;
      border-radius: 6px;
      font-size: 14px;
      font-weight: 700;
      color: #0f172a;
      padding: 9px 10px;
    }
    .notice {
      margin-top: 32px;
      padding: 14px 16px;
      background: #f8fafc;
      border: 1px solid #e2e8f0;
      border-radius: 8px;
      font-size: 12px;
      line-height: 1.6;
      color: #475569;
    }
    .notice p { margin: 0; }
    .notice p + p { margin-top: 6px; color: #334155; }
    @media print {
      body { background: #ffffff; padding: 0; }
      .sheet { border: none; border-radius: 0; padding: 16px 0; max-width: none; }
    }
  </style>
</head>
<body>
  <div class="sheet">
    <div class="header">
      <div>
        <h1 class="seller-name">${sellerName}</h1>
        ${sellerAddress ? `<p class="muted">${sellerAddress}</p>` : ''}
        ${sellerEmail ? `<p class="muted">${sellerEmail}</p>` : ''}
        ${sellerTaxId ? `<p class="muted">${escapeHtml(labels.taxId)}: ${sellerTaxId}</p>` : ''}
      </div>
      <div class="right">
        <h2 class="doc-title">${docTitle}</h2>
        <div class="badge">${statusText}</div>
        <p class="muted">${escapeHtml(labels.receiptNumber)}: <strong>${escapeHtml(receipt.receipt_number)}</strong></p>
        <p class="muted">${escapeHtml(labels.issuedDate)}: ${escapeHtml(formatReceiptDate(receipt.issued_at))}</p>
        ${receipt.paid_at ? `<p class="muted">${escapeHtml(labels.paidDate)}: ${escapeHtml(formatReceiptDate(receipt.paid_at))}</p>` : ''}
      </div>
    </div>

    <div class="grid">
      <div>
        <p class="section-label">${escapeHtml(labels.billTo)}</p>
        <p class="buyer-name">${buyerName}</p>
        ${buyerEmail && buyerEmail !== buyerName ? `<p class="muted">${buyerEmail}</p>` : ''}
        ${buyerAddress ? `<p class="muted">${buyerAddress}</p>` : ''}
        ${buyerCountry ? `<p class="muted">${buyerCountry}</p>` : ''}
        ${buyerTaxId ? `<p class="muted">${escapeHtml(labels.taxId)}: ${buyerTaxId}</p>` : ''}
      </div>
      <div>
        <p class="section-label">${escapeHtml(labels.paymentDetails)}</p>
        <div class="detail-row"><span>${escapeHtml(labels.orderId)}</span><span>#${receipt.order_id}</span></div>
        <div class="detail-row"><span>${escapeHtml(labels.reference)}</span><span>${escapeHtml(receipt.out_trade_no || '-')}</span></div>
        <div class="detail-row"><span>${escapeHtml(labels.paymentMethod)}</span><span>${escapeHtml(formatMethodLabel(receipt.payment_method))}</span></div>
        <div class="detail-row"><span>${escapeHtml(labels.currency)}</span><span>${escapeHtml((receipt.currency || 'USD').toUpperCase())}</span></div>
      </div>
    </div>

    <table>
      <thead>
        <tr>
          <th>${escapeHtml(labels.description)}</th>
          <th>${escapeHtml(labels.type)}</th>
          <th class="num">${escapeHtml(labels.creditUsd)}</th>
          <th class="num">${escapeHtml(labels.amountPaid)}</th>
        </tr>
      </thead>
      <tbody>
        <tr>
          <td><strong>${escapeHtml(receipt.item_description || `${receipt.seller.name || 'API'} Credit Top-up`)}</strong></td>
          <td>${escapeHtml(formatOrderTypeLabel(receipt.order_type))}</td>
          <td class="num">${escapeHtml(formatUsd(receipt.bonus_amount && receipt.bonus_amount > 0 ? baseCredit : receipt.credit_amount))}</td>
          <td class="num"><strong>${escapeHtml(formatMoney(receipt.pay_amount, receipt.currency))}</strong></td>
        </tr>
        ${bonusRow}
        ${refundRow}
      </tbody>
    </table>

    <div class="totals">
      <div class="total-row"><span>${escapeHtml(labels.creditIssued)}</span><span>${escapeHtml(formatUsd(receipt.credit_amount))} USD</span></div>
      <div class="total-row"><span>${escapeHtml(labels.totalPaid)}</span><span>${escapeHtml(formatMoney(receipt.pay_amount, receipt.currency))}</span></div>
      ${refundTotalRow}
      <div class="total-row net"><span>${escapeHtml(labels.netPaid)}</span><span>${escapeHtml(formatMoney(netPaid, receipt.currency))}</span></div>
    </div>

    <div class="notice">
      <p>${escapeHtml(labels.nonTaxInvoiceNotice)}</p>
      ${sellerFooter ? `<p>${sellerFooter}</p>` : ''}
    </div>
  </div>
</body>
</html>`
}

/**
 * Renders an authentic Japanese 領収書 (Ryoshusho) printable HTML document
 * with all dynamic fields strictly HTML-escaped.
 */
function buildJapaneseRyoshushoHtml(receipt: OrderReceiptData): string {
  const sellerName = escapeHtml((receipt.seller.name || 'APIサービス提供者').trim())
  const sellerAddress = escapeHtml(receipt.seller.address || '').replace(/\n/g, '<br />')
  const sellerEmail = escapeHtml(receipt.seller.email || '')
  const sellerTaxId = escapeHtml(receipt.seller.tax_id || '')
  const sellerFooter = escapeHtml(receipt.seller.footer_note || '').replace(/\n/g, '<br />')

  const buyerName = escapeHtml((receipt.buyer.name || receipt.buyer.email || 'お客様').trim())
  const buyerEmail = escapeHtml(receipt.buyer.email || '')
  const buyerAddress = escapeHtml(receipt.buyer.address || '').replace(/\n/g, '<br />')
  const buyerCountry = escapeHtml(receipt.buyer.country || '')
  const buyerTaxId = escapeHtml(receipt.buyer.tax_id || '')

  const itemDesc = escapeHtml(receipt.item_description || `${receipt.seller.name || 'API'} クレジットチャージ`)
  const issuedDate = escapeHtml(formatReceiptDate(receipt.issued_at))
  const paidDate = receipt.paid_at ? escapeHtml(formatReceiptDate(receipt.paid_at)) : ''
  const netPaid = Math.max(0, receipt.pay_amount - (receipt.refund_amount || 0))
  const statusText = escapeHtml(formatStatusLabel(receipt.status))

  const refundRow =
    receipt.refund_amount && receipt.refund_amount > 0
      ? `<div class="meta-row"><span>返金済額</span><span class="red">${escapeHtml(formatMoney(-receipt.refund_amount, receipt.currency))}</span></div>`
      : ''

  return `<!DOCTYPE html>
<html lang="ja">
<head>
  <meta charset="utf-8" />
  <title>領収書 - ${escapeHtml(receipt.receipt_number)}</title>
  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 32px;
      font-family: "Hiragino Kaku Gothic ProN", "Hiragino Sans", "Yu Gothic", "Meiryo", "Noto Sans JP", sans-serif;
      color: #0f172a;
      background: #f8fafc;
    }
    .sheet {
      max-width: 780px;
      margin: 0 auto;
      background: #ffffff;
      border: 1px solid #cbd5e1;
      border-top: 6px solid #1e293b;
      border-radius: 6px;
      padding: 40px 44px;
    }
    .top-bar {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      gap: 20px;
      margin-bottom: 24px;
    }
    .title {
      font-size: 28px;
      font-weight: 700;
      letter-spacing: 0.35em;
      margin: 0;
      color: #0f172a;
    }
    .doc-meta {
      text-align: right;
      font-size: 12px;
      color: #475569;
      line-height: 1.7;
    }
    .doc-meta strong { color: #0f172a; }
    .addressee {
      font-size: 18px;
      font-weight: 600;
      border-bottom: 2px solid #0f172a;
      padding-bottom: 8px;
      margin: 8px 0 6px;
      display: inline-block;
      min-width: 320px;
    }
    .buyer-sub { font-size: 12px; color: #475569; margin: 2px 0; line-height: 1.5; }
    .amount-box {
      margin: 24px 0;
      padding: 20px 24px;
      background: #f1f5f9;
      border: 1px solid #cbd5e1;
      border-radius: 6px;
      text-align: center;
    }
    .amount-label { font-size: 12px; color: #475569; margin: 0 0 6px; letter-spacing: 0.1em; }
    .amount-value { font-size: 28px; font-weight: 700; margin: 0; letter-spacing: 0.03em; }
    .proviso {
      margin: 10px 0 0;
      font-size: 13px;
      color: #334155;
    }
    .statement {
      font-size: 13px;
      color: #334155;
      margin: 0 0 24px;
      text-align: center;
    }
    .two-col {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 28px;
      margin-top: 20px;
      padding-top: 20px;
      border-top: 1px solid #e2e8f0;
    }
    .section-title {
      font-size: 11px;
      font-weight: 700;
      color: #64748b;
      letter-spacing: 0.08em;
      margin: 0 0 10px;
    }
    .meta-row {
      display: flex;
      justify-content: space-between;
      gap: 12px;
      font-size: 12.5px;
      padding: 4px 0;
      border-bottom: 1px dotted #e2e8f0;
    }
    .meta-row span:first-child { color: #64748b; }
    .meta-row span:last-child { font-weight: 600; text-align: right; word-break: break-all; }
    .red { color: #b91c1c; }
    .issuer-name { font-size: 15px; font-weight: 700; margin: 0 0 6px; }
    .issuer-line { font-size: 12.5px; color: #475569; margin: 2px 0; line-height: 1.6; }
    .notice {
      margin-top: 28px;
      padding: 12px 16px;
      background: #f8fafc;
      border: 1px solid #e2e8f0;
      border-radius: 6px;
      font-size: 11.5px;
      line-height: 1.65;
      color: #475569;
    }
    .notice p { margin: 0; }
    .notice p + p { margin-top: 4px; color: #334155; }
    @media print {
      body { background: #ffffff; padding: 0; }
      .sheet { border: none; border-radius: 0; padding: 16px 0; max-width: none; }
    }
  </style>
</head>
<body>
  <div class="sheet">
    <div class="top-bar">
      <h1 class="title">領収書</h1>
      <div class="doc-meta">
        <div>領収書番号：<strong>${escapeHtml(receipt.receipt_number)}</strong></div>
        <div>発行日：${issuedDate}</div>
        ${paidDate ? `<div>お支払日：${paidDate}</div>` : ''}
        <div>ステータス：${statusText}</div>
      </div>
    </div>

    <div>
      <div class="addressee">宛名：${buyerName} 様</div>
      ${buyerEmail && buyerEmail !== buyerName ? `<p class="buyer-sub">${buyerEmail}</p>` : ''}
      ${buyerAddress ? `<p class="buyer-sub">${buyerAddress}</p>` : ''}
      ${buyerCountry ? `<p class="buyer-sub">${buyerCountry}</p>` : ''}
      ${buyerTaxId ? `<p class="buyer-sub">登録番号 / Tax ID：${buyerTaxId}</p>` : ''}
    </div>

    <div class="amount-box">
      <p class="amount-label">領収金額</p>
      <p class="amount-value">${escapeHtml(formatMoney(netPaid, receipt.currency))}</p>
      <p class="proviso">但し API利用料として（${itemDesc}）</p>
    </div>

    <p class="statement">上記正に領収いたしました。</p>

    <div class="two-col">
      <div>
        <p class="section-title">お取引明細</p>
        <div class="meta-row"><span>注文番号</span><span>#${receipt.order_id}</span></div>
        <div class="meta-row"><span>取引参照番号</span><span>${escapeHtml(receipt.out_trade_no || '-')}</span></div>
        <div class="meta-row"><span>お支払方法</span><span>${escapeHtml(formatMethodLabel(receipt.payment_method))}</span></div>
        <div class="meta-row"><span>付与クレジット</span><span>${escapeHtml(formatUsd(receipt.credit_amount))} USD</span></div>
        <div class="meta-row"><span>お支払金額</span><span>${escapeHtml(formatMoney(receipt.pay_amount, receipt.currency))}</span></div>
        ${refundRow}
      </div>
      <div>
        <p class="section-title">発行元</p>
        <p class="issuer-name">${sellerName}</p>
        ${sellerAddress ? `<p class="issuer-line">${sellerAddress}</p>` : ''}
        ${sellerEmail ? `<p class="issuer-line">メール：${sellerEmail}</p>` : ''}
        ${sellerTaxId ? `<p class="issuer-line">登録番号 / Tax ID：${sellerTaxId}</p>` : ''}
      </div>
    </div>

    <div class="notice">
      <p>※ 本書は領収書（Payment Receipt）であり、適格請求書（インボイス）または税務上のインボイスではありません。</p>
      ${sellerFooter ? `<p>${sellerFooter}</p>` : ''}
    </div>
  </div>
</body>
</html>`
}

/**
 * Opens a clean printable receipt window and invokes browser Print / Save as PDF.
 * Returns true if the print window opened successfully, false if blocked by popup blocker.
 */
export function openPrintableReceipt(
  receipt: OrderReceiptData,
  labels: ReceiptPdfLabels = {}
): boolean {
  const html = buildPrintableReceiptHtml(receipt, labels)
  const popup = window.open('', '_blank', 'width=880,height=920')
  if (!popup) return false
  popup.document.open()
  popup.document.write(html)
  popup.document.close()
  popup.focus()
  setTimeout(() => {
    try {
      popup.print()
    } catch {
      // Ignore print cancellation errors
    }
  }, 150)
  return true
}
