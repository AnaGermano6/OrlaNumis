// Photos of the user's own for a coin's side: a file from the computer, or a
// photo found on the net, given by its link (the image's, or the page's that
// shows it). They are uploaded as they are; one from a link keeps the link in
// the coin's notes, as the credit of the photos the app finds does.
import { proxyImage, scrapeImage } from '@/api/client'
import { t } from '@/i18n'
import type { PhotoSide } from '@/utils/coinPhotos'

/** A photo of the user's chosen for a side, not yet saved. */
export interface OwnPhoto {
  file: File
  /** What the photo shows while choosing (an object URL of the file); '' when the browser has none. */
  preview: string
  /** The link it was found at, when it came from one. */
  link?: string
}

export type OwnPhotoChoice = Partial<Record<PhotoSide, OwnPhoto>>

/** The image types the server stores, with the extension it reads them by. */
const OWN_PHOTO_TYPES: Record<string, string> = {
  'image/jpeg': '.jpg',
  'image/jpg': '.jpg',
  'image/pjpeg': '.jpg',
  'image/png': '.png',
  'image/webp': '.webp',
  'image/gif': '.gif',
}

/** For a file input: the images the server takes. */
export const OWN_PHOTO_ACCEPT = 'image/jpeg,image/png,image/webp,image/gif'

/** The server's limit for one photo. */
export const OWN_PHOTO_MAX_BYTES = 20 * 1024 * 1024

/** Why a photo of the user's cannot be used: not a JPEG, PNG, WebP or GIF; too big; or no photo at the link. */
export type OwnPhotoProblem = 'type' | 'size' | 'link'

export class OwnPhotoError extends Error {
  constructor(readonly problem: OwnPhotoProblem) {
    super(`own photo: ${problem}`)
    this.name = 'OwnPhotoError'
  }
}

/** The message for a photo that cannot be used. */
export function ownPhotoProblemMessage(error: unknown): string {
  const problem = error instanceof OwnPhotoError ? error.problem : 'link'
  return t(`photos.own.problems.${problem}`)
}

/** The photo as the server takes it, named by its type ("photo.jpg"). */
export function ownPhotoFile(blob: Blob, name = 'photo'): File {
  const type = blob.type.split(';')[0]!.trim().toLowerCase()
  const extension = OWN_PHOTO_TYPES[type]
  if (!extension) throw new OwnPhotoError('type')
  if (blob.size > OWN_PHOTO_MAX_BYTES) throw new OwnPhotoError('size')
  const base = name.replace(/\.[^./\\]*$/, '').trim() || 'photo'
  return new File([blob], `${base}${extension}`, { type: type === 'image/png' || type === 'image/webp' || type === 'image/gif' ? type : 'image/jpeg' })
}

function previewOf(file: File): string {
  return typeof URL.createObjectURL === 'function' ? URL.createObjectURL(file) : ''
}

/** Lets the browser forget a photo's preview once it is no longer shown. */
export function releaseOwnPhoto(photo: OwnPhoto | undefined): void {
  if (photo?.preview.startsWith('blob:') && typeof URL.revokeObjectURL === 'function') URL.revokeObjectURL(photo.preview)
}

/** A photo from the computer. */
export function ownPhotoFromFile(file: File): OwnPhoto {
  const chosen = ownPhotoFile(file, file.name)
  return { file: chosen, preview: previewOf(chosen) }
}

function httpLink(text: string): string {
  try {
    const url = new URL(text.trim())
    if (url.protocol === 'http:' || url.protocol === 'https:') return url.href
  } catch {
    // Not a link at all.
  }
  throw new OwnPhotoError('link')
}

/**
 * A photo found on the net. The server fetches it (the browser could not:
 * most sites do not let another page read their images); a page's link gives
 * the photo the page shows as its own (its og:image).
 */
export async function ownPhotoFromLink(text: string): Promise<OwnPhoto> {
  const link = httpLink(text)
  let blob: Blob | undefined
  try {
    blob = (await proxyImage(link)).data as Blob
  } catch {
    let found = ''
    try {
      found = (await scrapeImage(link)).data.imageUrl?.trim() ?? ''
    } catch {
      // The page shows no photo of its own either.
    }
    if (!found) throw new OwnPhotoError('link')
    try {
      blob = (await proxyImage(found)).data as Blob
    } catch {
      throw new OwnPhotoError('link')
    }
  }
  const file = ownPhotoFile(blob)
  return { file, preview: previewOf(file), link }
}

/** The credit line kept in the notes: where a photo from a link came from ("Foto do anverso: www.x.pt – https://…"). */
export function ownPhotoCreditLine(side: PhotoSide, photo: OwnPhoto): string | undefined {
  if (!photo.link) return undefined
  const host = new URL(photo.link).hostname
  const line = t(side === 'obverse' ? 'photos.creditObverse' : 'photos.creditReverse', { credit: host })
  const full = `${line} – ${photo.link}`
  // The server keeps a credit of at most 500 characters.
  return full.length <= 500 ? full : line
}
