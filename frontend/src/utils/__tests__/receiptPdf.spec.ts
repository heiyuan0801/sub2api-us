import { describe, expect, it } from 'vitest'
import {
  buildPrintableReceiptHtml,
  buildReceiptPdfBytes,
  generateReceiptPdfBlob,
  hasNonLatinReceiptContent,
  type OrderReceiptData,
} from '../receiptPdf'

const sampleReceipt: OrderReceiptData = {
  document_title: 'Payment Receipt',
  receipt_number: 'REC-1042-20261205',
  issued_at: '2026-12-05T03:00:00Z',
  paid_at: '2026-12-05T02:58:12Z',
  order_id: 1042,
  out_trade_no: 'ORD-20261205-ABC123',
  order_type: 'balance',
  item_description: 'API Balance Top-up ($50.00 USD)',
  payment_method: 'stripe',
  status: 'COMPLETED',
  currency: 'USD',
  pay_amount: 50,
  credit_amount: 55,
  bonus_amount: 5,
  refund_amount: 0,
  seller: {
    name: 'Acme AI Gateway Inc.',
    address: '548 Market St, Suite 12345\nSan Francisco, CA 94104, USA',
    email: 'billing@acme.example',
    tax_id: 'US-EIN-12-3456789',
    footer_note: 'Questions? Contact billing@acme.example.',
  },
  buyer: {
    name: 'Jane Doe (Engineering)',
    email: 'jane@customer.example',
    address: '100 Main St\nAustin, TX 78701',
    country: 'United States',
    tax_id: 'EU123456789',
  },
}

describe('receiptPdf', () => {
  it('generates a structurally valid PDF 1.4 document with exact xref offsets', () => {
    const bytes = buildReceiptPdfBytes(sampleReceipt)
    const text = new TextDecoder('latin1').decode(bytes)

    expect(text.startsWith('%PDF-1.4\n')).toBe(true)
    expect(text.endsWith('%%EOF\n')).toBe(true)
    expect(text).toContain('(PAYMENT RECEIPT)')
    expect(text).toContain('REC-1042-20261205')
    expect(text).toContain('Acme AI Gateway Inc.')
    // Escaped parentheses in buyer name
    expect(text).toContain('(Jane Doe \\(Engineering\\))')
    // Non-tax-invoice disclosure included (may wrap across two lines)
    expect(text).toContain('This Payment Receipt confirms payment received')
    expect(text).toContain('VAT or tax invoice.')

    // Verify every xref entry points to the exact byte offset of its object
    const xrefMatch = text.match(/xref\n0 (\d+)\n([\s\S]+?)trailer\n/)
    expect(xrefMatch).not.toBeNull()
    const objCount = Number(xrefMatch![1]) - 1
    const entries = xrefMatch![2].trim().split('\n')
    expect(entries).toHaveLength(objCount + 1)

    for (let i = 1; i <= objCount; i++) {
      const offset = Number(entries[i].slice(0, 10))
      const slice = text.slice(offset, offset + 12)
      expect(slice.startsWith(`${i} 0 obj\n`)).toBe(true)
    }

    // Verify startxref points directly to "xref\n"
    const startXrefMatch = text.match(/startxref\n(\d+)\n%%EOF\n$/)
    expect(startXrefMatch).not.toBeNull()
    const xrefOffset = Number(startXrefMatch![1])
    expect(text.slice(xrefOffset, xrefOffset + 5)).toBe('xref\n')
  })

  it('produces an application/pdf Blob with non-zero size', () => {
    const blob = generateReceiptPdfBlob(sampleReceipt)
    expect(blob.type).toBe('application/pdf')
    expect(blob.size).toBeGreaterThan(500)
  })

  it('handles refunded orders cleanly', () => {
    const refunded: OrderReceiptData = {
      ...sampleReceipt,
      status: 'PARTIALLY_REFUNDED',
      refund_amount: 15,
    }
    const text = new TextDecoder('latin1').decode(buildReceiptPdfBytes(refunded))
    expect(text).toContain('(PARTIALLY REFUNDED)')
    expect(text).toContain('(-$15.00 USD)')
    expect(text).toContain('($35.00 USD)')
  })

  it('detects non-Latin content for printable fallback guidance', () => {
    expect(hasNonLatinReceiptContent(sampleReceipt)).toBe(false)
    expect(
      hasNonLatinReceiptContent({
        ...sampleReceipt,
        buyer: { ...sampleReceipt.buyer, name: '株式会社テスト' },
      })
    ).toBe(true)
    expect(
      hasNonLatinReceiptContent({
        ...sampleReceipt,
        seller: { ...sampleReceipt.seller, name: '星海科技有限会社' },
      })
    ).toBe(true)
  })

  it('escapes HTML injection payloads in printable receipt HTML', () => {
    const malicious: OrderReceiptData = {
      ...sampleReceipt,
      buyer: {
        ...sampleReceipt.buyer,
        name: '<script>alert("xss")</script>',
        address: '123 <b>Evil</b> St',
      },
      seller: {
        ...sampleReceipt.seller,
        footer_note: '<img src=x onerror=alert(1)>',
      },
    }
    const html = buildPrintableReceiptHtml(malicious)
    expect(html).not.toContain('<script>')
    expect(html).not.toContain('<img src=x')
    expect(html).toContain('&lt;script&gt;alert(&quot;xss&quot;)&lt;/script&gt;')
    expect(html).toContain('&lt;img src=x onerror=alert(1)&gt;')
    expect(html).toContain('Payment Receipt')
  })

  it('renders authentic Japanese 領収書 layout with HTML escaping when locale is ja', () => {
    const jpReceipt: OrderReceiptData = {
      ...sampleReceipt,
      buyer: {
        ...sampleReceipt.buyer,
        name: '株式会社テスト <script>alert(1)</script>',
      },
      seller: {
        ...sampleReceipt.seller,
        name: 'クラウドゲートウェイ株式会社',
      },
    }

    const html = buildPrintableReceiptHtml(jpReceipt, { locale: 'ja' })
    expect(html).toContain('<html lang="ja">')
    expect(html).toContain('領収書')
    expect(html).toContain('宛名：株式会社テスト &lt;script&gt;alert(1)&lt;/script&gt; 様')
    expect(html).toContain('但し API利用料として')
    expect(html).toContain('発行日')
    expect(html).toContain('領収金額')
    expect(html).toContain('適格請求書（インボイス）')
    expect(html).not.toContain('<script>')
  })
})
