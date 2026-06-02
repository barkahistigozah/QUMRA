import { useEffect, useState } from 'react'
import QRCode from 'qrcode'

type QrisCodeProps = {
  payload: string
}

export function QrisCode({ payload }: QrisCodeProps) {
  const [result, setResult] = useState<{ dataUrl: string; error: boolean; payload: string }>({
    dataUrl: '',
    error: false,
    payload: '',
  })

  useEffect(() => {
    let active = true
    QRCode.toDataURL(payload, { errorCorrectionLevel: 'M', margin: 2, width: 280 })
      .then((url) => {
        if (active) {
          setResult({ dataUrl: url, error: false, payload })
        }
      })
      .catch(() => {
        if (active) {
          setResult({ dataUrl: '', error: true, payload })
        }
      })
    return () => {
      active = false
    }
  }, [payload])

  const isCurrentPayload = result.payload === payload

  if (isCurrentPayload && result.error) {
    return <div className="qris-placeholder error">QRIS belum bisa dibuat. Hubungi seller untuk bantuan.</div>
  }

  if (!isCurrentPayload || !result.dataUrl) {
    return <div className="qris-placeholder">Menyiapkan QRIS...</div>
  }

  return <img className="qris-image" src={result.dataUrl} alt="QRIS pembayaran order QUMRA" />
}
