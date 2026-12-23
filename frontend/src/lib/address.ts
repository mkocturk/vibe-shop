/** A number from 1 up in the address, or undefined if there is none. */
export const numberIn = (text: string | null) => (text !== null && /^[1-9]\d{0,14}$/.test(text) ? Number(text) : undefined)
