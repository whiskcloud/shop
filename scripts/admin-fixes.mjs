const ownOutlet = ["product.list", "promotion.list"]

export const fixes = (code, id) => {
  if (!/@medusajs[\\/]dashboard[\\/]dist[\\/](product|promotion)-list-[^\\/]*\.mjs$/.test(id)) return null
  const zone = ownOutlet.find((z) => code.includes(`widgetsZonePrefix: "${z}",`))
  if (!zone) return null
  const fixed = code.replace(`widgetsZonePrefix: "${zone}",`, `widgetsZonePrefix: "${zone}",\n      hasOutlet: false,`)
  if (!code.includes("LayoutComposer,")) {
    throw new Error(`admin-fixes: ${id} no longer draws its list with LayoutComposer, so the fix for drawers opening twice does not apply. Open its page, and drop the fix from scripts/admin-fixes.mjs if the drawer opens once.`)
  }
  return fixed
}

export const plugin = () => ({
  name: "whisk-admin-fixes",
  enforce: "pre",
  transform(code, id) {
    const fixed = fixes(code, id)
    return fixed === null ? null : { code: fixed, map: null }
  },
})
