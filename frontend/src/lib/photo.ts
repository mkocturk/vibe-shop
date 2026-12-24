const MAX_SIDE = 1200 // pixels, enough for the largest place a photo is shown, also on a sharp screen
const MAX_BYTES = 1 << 20 // the API's limit

/** Makes a small JPEG of a photo, without what the camera wrote in it, such as the place. Transparent parts become white.
 * Fails when the browser cannot open the file. */
export async function shrinkPhoto(file: Blob): Promise<Blob> {
  const image = await createImageBitmap(file) // turned the way the camera was held
  const scale = Math.min(1, MAX_SIDE / Math.max(image.width, image.height))
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(image.width * scale))
  canvas.height = Math.max(1, Math.round(image.height * scale))
  const context = canvas.getContext('2d')!
  context.fillStyle = 'white'
  context.fillRect(0, 0, canvas.width, canvas.height)
  context.imageSmoothingQuality = 'high'
  context.drawImage(image, 0, 0, canvas.width, canvas.height)
  image.close()
  for (const quality of [0.85, 0.7, 0.5]) {
    const photo = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality))
    if (photo && photo.size <= MAX_BYTES) return photo
  }
  throw new Error('the photo cannot be made small enough')
}
