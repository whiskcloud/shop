import { defineWidgetConfig } from "@medusajs/admin-sdk"
import { ShopSetup } from "../lib/shop-setup"

const OnOrders = () => <ShopSetup always={false} />

export const config = defineWidgetConfig({ zone: "order.list.before" })

export default OnOrders
