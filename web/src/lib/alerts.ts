import Swal from 'sweetalert2'

const alert = Swal.mixin({
  confirmButtonText: 'OK',
  confirmButtonColor: '#2563eb',
  heightAuto: false,
  keydownListenerCapture: true,
})

export function showSuccess() {
  return alert.fire({
    title: 'Berhasil',
    icon: 'success',
    allowOutsideClick: false,
    allowEscapeKey: false,
  })
}

export function showError(error: unknown, fallback: string) {
  return alert.fire({
    title: 'Gagal',
    text: error instanceof Error ? error.message : fallback,
    icon: 'error',
  })
}

interface Confirmation {
  title: string
  text: string
  confirmButtonText: string
  danger?: boolean
  failureMessage: string
  run: () => Promise<void>
}

export async function confirmAction({
  title, text, confirmButtonText, danger = true, failureMessage, run,
}: Confirmation) {
  const result = await alert.fire({
    title,
    text,
    icon: 'warning',
    confirmButtonText,
    confirmButtonColor: danger ? '#b91c1c' : '#2563eb',
    cancelButtonText: 'Batal',
    showCancelButton: true,
    focusCancel: true,
    showLoaderOnConfirm: true,
    allowOutsideClick: () => !Swal.isLoading(),
    allowEscapeKey: () => !Swal.isLoading(),
    preConfirm: async () => {
      try {
        await run()
        return { ok: true } as const
      } catch (error) {
        return { ok: false, error } as const
      }
    },
  })

  if (!result.isConfirmed || !result.value) return
  if (result.value.ok) await showSuccess()
  else await showError(result.value.error, failureMessage)
}

export async function promptStockQuantity(unit: string, current: string, serialized: boolean, save: (quantity: string, serials: string[]) => Promise<void>) {
  const result = await alert.fire({
    title: 'Tambah Stok',
    text: 'Stok saat ini: ' + current + ' ' + unit,
    input: serialized ? 'textarea' : 'text',
    inputLabel: serialized
      ? 'Nomor seri. Masukkan satu nomor per baris'
      : 'Jumlah yang ditambahkan (' + unit + ')',
    inputAttributes: serialized ? { rows: '5' } : { inputmode: 'decimal', maxlength: '20' },
    confirmButtonText: 'Tambah Stok',
    cancelButtonText: 'Batal',
    showCancelButton: true,
    showLoaderOnConfirm: true,
    allowOutsideClick: () => !Swal.isLoading(),
    allowEscapeKey: () => !Swal.isLoading(),
    preConfirm: async (raw: string) => {
      const serials = serialized ? raw.split(/\r?\n/).map(line => line.trim()).filter(Boolean) : []
      if (serialized && new Set(serials).size !== serials.length) {
        Swal.showValidationMessage('Nomor seri tidak boleh berulang.')
        return false
      }
      const quantity = serialized ? String(serials.length) : raw.trim().replace(',', '.')
      if (!/^\d+(\.\d{1,3})?$/.test(quantity) || !/[1-9]/.test(quantity)) {
        Swal.showValidationMessage(serialized ? 'Masukkan minimal satu nomor seri.' : 'Masukkan jumlah lebih dari nol dengan maksimal 3 angka desimal.')
        return false
      }
      try {
        await save(quantity, serials)
        return true
      } catch (error) {
        Swal.showValidationMessage(error instanceof Error ? error.message : 'Gagal menambah stok. Coba lagi.')
        return false
      }
    },
  })

  if (result.isConfirmed) await showSuccess()
}
