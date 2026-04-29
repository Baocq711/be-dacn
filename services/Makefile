# Root Makefile — seed all services in dependency order

seed-address:
	cd address-service && $(MAKE) seed

seed-auth:
	cd auth-service && $(MAKE) seed

seed-product:
	cd product-service && $(MAKE) seed

seed-cart:
	cd cart-service && $(MAKE) seed

seed-order:
	cd order-service && $(MAKE) seed

seed-all: seed-address seed-auth seed-product seed-cart seed-order
	@echo "All services seeded successfully"

.PHONY: seed-address seed-auth seed-product seed-cart seed-order seed-all