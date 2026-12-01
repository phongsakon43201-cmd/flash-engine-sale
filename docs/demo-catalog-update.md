# Update the demo flash-sale product

The demo page reads its product title and image from MongoDB. The image file is served from `/iphone-18-pro-max.jpg`; update the known demo product's `image_url` to that same-origin path with:

```powershell
$env:MONGO_URI = '<MongoDB Atlas URI for the isolated demo database>'
$env:MONGO_DB_NAME = 'flashsale_demo'
$env:CONFIRM_DEMO_DB_UPDATE = '1'
go run ./scripts/update_demo_product
```

The command updates exactly the product ID `6b0eb3ffc058d6f5e4452156` if its title is `iPhone 18 Pro Max 1TB` and it is a flash-sale product. It refuses to run unless the database name is `flashsale_demo`, the confirmation variable is set, and exactly one matching product exists. It changes only `image_url` and the update timestamp; title, price, and stock are untouched. Never set `MONGO_URI` to a production database.
