package repository

import (
	"context"
	"database/sql"
	"fmt"
	"server/internal/logger"
	"server/internal/models"
)

type Repository struct {
	db Pool
}

func NewRepository(db Pool) *Repository {
	return &Repository{db: db}
}

func (t *Repository) beginTx(ctx context.Context) (*sql.Tx, error) {
	return t.db.GetPool().BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
}

func createTypeProduct(tx *sql.Tx, ctx context.Context, type_product string) (*models.TypeProducts, error) {
	var typeProd models.TypeProducts

	query := `INSERT INTO types_products (type) 
				VALUES($1)
				ON CONFLICT (type) DO NOTHING
				RETURNING id, type`

	err := tx.QueryRowContext(ctx, query, type_product).Scan(&typeProd.Id, &typeProd.Type)

	if err == sql.ErrNoRows {
		err = tx.QueryRowContext(ctx,
			"SELECT id, type FROM types_products WHERE type = $1",
			type_product,
		).Scan(&typeProd.Id, &typeProd.Type)
	} else if err != sql.ErrNoRows && err != nil {
		return nil, err
	}

	return &typeProd, nil
}

func createPhoto(tx *sql.Tx, ctx context.Context, photo string) (*models.Photos, error) {
	var photoProd models.Photos

	query := `INSERT INTO photos (photo) 
				VALUES($1)
				ON CONFLICT (photo) DO NOTHING
				RETURNING id, photo`

	err := tx.QueryRowContext(ctx, query, photo).Scan(&photoProd.Id, &photoProd.Photo)

	if err == sql.ErrNoRows {
		err = tx.QueryRowContext(ctx,
			"SELECT id, photo FROM photos WHERE photo = $1",
			photo,
		).Scan(&photoProd.Id, &photoProd.Photo)
	} else if err != sql.ErrNoRows && err != nil {
		return nil, err
	}

	return &photoProd, nil
}

func (t *Repository) CreateFullProduct(ctx context.Context, params *models.ProductsDTO) (*models.Products, error) {
	var product models.Products

	tx, err := t.beginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("Error begin trasaction: %w", err)
	}
	defer func() {
		if err != nil {
			if errTx := tx.Rollback(); errTx != nil {
				logger, _ := logger.NewLogger()
				logger.Error(err.Error())
			}
		}
	}()

	typeProd, err := createTypeProduct(tx, ctx, params.TypeProduct)
	if err != nil {
		return nil, fmt.Errorf("Error create type product: %w", err)
	}

	photoProd, err := createPhoto(tx, ctx, params.Photo)
	if err != nil {
		return nil, fmt.Errorf("Error create photo: %w", err)
	}

	query := `INSERT INTO products (type_product_id, photo_id, name, price_diller, price_retail, quantity)
			VALUES($1,$2,$3,$4,$5,$6)
			RETURNING id, 
			type_product_id,
    		photo_id,
			name, 
			price_diller, 
			price_retail, 
			quantity`

	err = tx.QueryRowContext(ctx,
		query,
		typeProd.Id,
		photoProd.Id,
		params.Name,
		params.PriceDiller,
		params.PriceRetail,
		params.Quantity,
	).Scan(
		&product.Id,
		&product.TypeProductID,
		&product.PhotoID,
		&product.Name,
		&product.PriceDiller,
		&product.PriceRetail,
		&product.Quantity)

	if err != nil {
		return nil, fmt.Errorf("Error create product: %w", err)
	}

	if errTx := tx.Commit(); errTx != nil {
		return nil, fmt.Errorf("Error commit: %w", err)
	}

	return &product, nil
}

func (r *Repository) SelectAllTypes(ctx context.Context) ([]models.TypeProducts, error) {
	var typeProducts []models.TypeProducts

	query := `SELECT id, type
				FROM types_products
				`

	rows, err := r.db.GetPool().QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Error: method get all links: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var typeProduct models.TypeProducts

		err := rows.Scan(
			&typeProduct.Id,
			&typeProduct.Type,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		typeProducts = append(typeProducts, typeProduct)
	}

	return typeProducts, nil
}

func (r *Repository) SelectAllProductsOfType(ctx context.Context, typeProducts string) ([]models.ProductsDTO, error) {
	var products []models.ProductsDTO

	query := `SELECT 
				types_products.type AS type, 
				photos.photo AS photo, 
				name, 
				price_diller, 
				price_retail, 
				quantity
	FROM products
	INNER JOIN types_products ON products.type_product_id = types_products.id	
	INNER JOIN photos ON products.photo_id = photos.id	
	WHERE type_product_id IN (SELECT id FROM types_products WHERE type = $1)`

	rows, err := r.db.GetPool().QueryContext(ctx, query, typeProducts)
	if err != nil {
		return nil, fmt.Errorf("Error: method get all links: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var product models.ProductsDTO

		err := rows.Scan(
			&product.TypeProduct,
			&product.Photo,
			&product.Name,
			&product.PriceDiller,
			&product.PriceRetail,
			&product.Quantity,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		products = append(products, product)
	}

	return products, nil
}

func (r *Repository) SelectAllProducts(ctx context.Context) ([]models.ProductsDTO, error) {
	query := `
        SELECT 
            types_products.type AS type, 
            photos.photo AS photo, 
            products.name, 
            products.price_diller, 
            products.price_retail, 
            products.quantity
        FROM products
        INNER JOIN types_products ON products.type_product_id = types_products.id
        INNER JOIN photos ON products.photo_id = photos.id
        ORDER BY products.id DESC
    `

	rows, err := r.db.GetPool().QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var products []models.ProductsDTO
	for rows.Next() {
		var p models.ProductsDTO
		if err := rows.Scan(&p.TypeProduct, &p.Photo, &p.Name,
			&p.PriceDiller, &p.PriceRetail, &p.Quantity); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		products = append(products, p)
	}

	return products, rows.Err()
}

// func (r *Repository) DeleteProduct(ctx context.Context)
