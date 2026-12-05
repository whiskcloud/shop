import { defineWidgetConfig } from "@medusajs/admin-sdk"
import { ShopSetup } from "../lib/shop-setup"

const OnStore = () => <ShopSetup always />

export const config = defineWidgetConfig({ zone: "store.details.before" })

export default OnStore
