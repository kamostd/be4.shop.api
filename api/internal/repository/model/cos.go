package model

// поправь под свой пакет

// address
const (
	AddressTable = "address"

	AddressIdColumn      = "id"
	AddressCountryColumn = "country"
	AddressCityColumn    = "city"
	AddressStreetColumn  = "street"

	AddressUniqueAddressConstraint = "unique_address"
)

// images
const (
	ImagesTable = "images"

	ImagesIdColumn    = "id"
	ImagesImageColumn = "image"
)

// supplier
const (
	SupplierTable = "supplier"

	SupplierIdColumn          = "id"
	SupplierNameColumn        = "name"
	SupplierPhoneNumberColumn = "phone_number"
	SupplierAddressIdColumn   = "address_id"

	SupplierFkConstraintAddressId       = "supplier_address_id_fkey"
	SupplierUniqueConstraintPhoneNumber = "supplier_phone_number_key"
)

// product
const (
	ProductTable = "product"

	ProductIdColumn             = "id"
	ProductNameColumn           = "name"
	ProductCategoryColumn       = "category"
	ProductPriceColumn          = "price"
	ProductAvailableStockColumn = "available_stock"
	ProductLastUpdateDateColumn = "last_update_date"
	ProductSupplierIdColumn     = "supplier_id"
	ProductImageIdColumn        = "image_id"

	ProductFkConstraintSupplierId = "product_supplier_id_fkey"
	ProductFkConstraintImageId    = "product_image_id_fkey"

	ProductCheckPrice          = "product_price_check"
	ProductCheckAvailableStock = "product_available_stock_check"
)

// client
const (
	ClientTable = "client"

	ClientIdColumn               = "id"
	ClientNameColumn             = "client_name"
	ClientSurnameColumn          = "client_surname"
	ClientBirthdayColumn         = "birthday"
	ClientGenderColumn           = "gender"
	ClientRegistrationDateColumn = "registration_date"
	ClientAddressIdColumn        = "address_id"

	ClientFkConstraintAddressId = "client_address_id_fkey"
	ClientCheckBirthday         = "client_birthday_check"
	ClientCheckGender           = "client_gender_check"
)
