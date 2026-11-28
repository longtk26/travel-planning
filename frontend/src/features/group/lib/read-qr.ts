import jsQR from "jsqr";

/**
 * Reads a bank QR in the browser (E7-S6). Returns the QR's text, or null when the image holds no readable QR, and a
 * re-encoded copy of the image (at most 800 px, metadata stripped) to keep when the code is not a bank QR.
 */
export async function readQrImage(file: File): Promise<{ text: string | null; image: Blob }> {
  const bitmap = await createImageBitmap(file);
  try {
    const text = decode(bitmap, 1600) ?? decode(bitmap, 800);
    return { text, image: await reencode(bitmap, 800) };
  } finally {
    bitmap.close();
  }
}

function canvasFor(bitmap: ImageBitmap, maxSide: number) {
  const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(bitmap.width * scale));
  canvas.height = Math.max(1, Math.round(bitmap.height * scale));
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  if (!ctx) throw new Error("canvas unavailable");
  ctx.fillStyle = "#fff"; // transparent PNGs decode better on white
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  return { canvas, ctx };
}

function decode(bitmap: ImageBitmap, maxSide: number): string | null {
  const { canvas, ctx } = canvasFor(bitmap, maxSide);
  const data = ctx.getImageData(0, 0, canvas.width, canvas.height);
  return jsQR(data.data, data.width, data.height, { inversionAttempts: "attemptBoth" })?.data ?? null;
}

async function reencode(bitmap: ImageBitmap, maxSide: number): Promise<Blob> {
  const { canvas } = canvasFor(bitmap, maxSide);
  for (const quality of [0.9, 0.75, 0.6]) {
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", quality));
    if (blob && blob.size <= 1_000_000) return blob;
  }
  throw new Error("image too large");
}
