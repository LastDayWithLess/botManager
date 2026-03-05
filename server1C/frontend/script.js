const API_URL = '';  
let currentType = '';
let types = [];

// Константы для ограничений
const MAX_FILE_SIZE = 10 * 1024 * 1024;
const MAX_IMAGE_WIDTH = 1200;
const MAX_IMAGE_HEIGHT = 1200;
const JPEG_QUALITY = 0.8;
const REQUEST_TIMEOUT = 30000;

// Ограничения для названия
const MIN_NAME_LENGTH = 3;
const MAX_NAME_LENGTH = 20;

// Ограничения для цен
const MIN_PRICE = 0;
const MAX_PRICE = 10000000;
const MAX_PRICE_DECIMALS = 2;

// Ограничения для количества
const MIN_QUANTITY = 0;
const MAX_QUANTITY = 1000000;

document.addEventListener('DOMContentLoaded', () => {
    loadTypes();
    loadProducts();

    document.getElementById('productTypeSelect').addEventListener('change', function() {
        if (document.getElementById('selectTab').classList.contains('active')) {
            document.getElementById('productType').value = this.value;
        }
    });

    document.getElementById('productTypeInput').addEventListener('input', function() {
        if (document.getElementById('inputTab').classList.contains('active')) {
            document.getElementById('productType').value = this.value;
        }
    });

    document.getElementById('productPhoto').addEventListener('change', function(e) {
        const preview = document.getElementById('photoPreview');
        const file = e.target.files[0];
        
        if (file) {
            if (file.size > MAX_FILE_SIZE) {
                showError(`Файл слишком большой. Максимальный размер: ${MAX_FILE_SIZE / 1024 / 1024} МБ`);
                this.value = '';
                preview.innerHTML = '';
                return;
            }
            
            const reader = new FileReader();
            reader.onload = function(e) {
                preview.innerHTML = `<img src="${e.target.result}" style="max-width: 100px; border-radius: 5px;">`;
            };
            reader.readAsDataURL(file);
        } else {
            preview.innerHTML = '';
        }
    });

    window.onclick = function(event) {
        const modal = document.getElementById('productModal');
        if (event.target === modal) {
            closeModal();
        }
    };
});

// Улучшенная функция сжатия с проверками
async function compressImage(file, maxWidth = MAX_IMAGE_WIDTH, quality = JPEG_QUALITY) {
    return new Promise((resolve, reject) => {
        if (!file.type.startsWith('image/')) {
            reject(new Error('Файл должен быть изображением'));
            return;
        }

        const reader = new FileReader();
        reader.readAsDataURL(file);
        
        reader.onload = (e) => {
            const img = new Image();
            img.src = e.target.result;
            
            img.onload = () => {
                if (img.width <= maxWidth && img.height <= MAX_IMAGE_HEIGHT && file.size < 500 * 1024) {
                    resolve(e.target.result);
                    return;
                }
                
                const canvas = document.createElement('canvas');
                
                let width = img.width;
                let height = img.height;
                
                if (width > maxWidth) {
                    height = (height / width) * maxWidth;
                    width = maxWidth;
                }
                
                if (height > MAX_IMAGE_HEIGHT) {
                    width = (width / height) * MAX_IMAGE_HEIGHT;
                    height = MAX_IMAGE_HEIGHT;
                }
                
                canvas.width = Math.round(width);
                canvas.height = Math.round(height);
                
                const ctx = canvas.getContext('2d');
                ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
                
                canvas.toBlob((blob) => {
                    if (!blob) {
                        reject(new Error('Не удалось сжать изображение'));
                        return;
                    }
                    
                    if (blob.size > file.size) {
                        resolve(e.target.result);
                        return;
                    }
                    
                    const compressedReader = new FileReader();
                    compressedReader.readAsDataURL(blob);
                    compressedReader.onload = () => resolve(compressedReader.result);
                    compressedReader.onerror = reject;
                }, 'image/jpeg', quality);
            };
            
            img.onerror = () => reject(new Error('Не удалось загрузить изображение'));
        };
        
        reader.onerror = reject;
    });
}

// Функция валидации названия
function validateName(name) {
    if (!name || name.trim() === '') {
        return 'Название не может быть пустым';
    }
    
    const trimmedName = name.trim();
    
    if (trimmedName.length < MIN_NAME_LENGTH) {
        return `Название должно содержать минимум ${MIN_NAME_LENGTH} символа`;
    }
    
    if (trimmedName.length > MAX_NAME_LENGTH) {
        return `Название не может быть длиннее ${MAX_NAME_LENGTH} символов`;
    }
    
    const invalidChars = /[<>{}[\]\\\/]/;
    if (invalidChars.test(trimmedName)) {
        return 'Название содержит недопустимые символы';
    }
    
    return null;
}

// Функция валидации цены
function validatePrice(price, fieldName) {
    if (isNaN(price) || price === null || price === '') {
        return `${fieldName} должна быть числом`;
    }
    
    if (price < MIN_PRICE) {
        return `${fieldName} не может быть меньше ${MIN_PRICE}`;
    }
    
    if (price > MAX_PRICE) {
        return `${fieldName} не может быть больше ${MAX_PRICE.toLocaleString()}`;
    }
    
    const priceStr = price.toString();
    if (priceStr.includes('.')) {
        const decimals = priceStr.split('.')[1].length;
        if (decimals > MAX_PRICE_DECIMALS) {
            return `${fieldName} может иметь максимум ${MAX_PRICE_DECIMALS} знака после запятой`;
        }
    }
    
    return null;
}

// Функция валидации количества
function validateQuantity(quantity) {
    if (isNaN(quantity) || quantity === null || quantity === '') {
        return 'Количество должно быть числом';
    }
    
    if (!Number.isInteger(quantity)) {
        return 'Количество должно быть целым числом';
    }
    
    if (quantity < MIN_QUANTITY) {
        return `Количество не может быть меньше ${MIN_QUANTITY}`;
    }
    
    if (quantity > MAX_QUANTITY) {
        return `Количество не может быть больше ${MAX_QUANTITY.toLocaleString()}`;
    }
    
    return null;
}

// Функция валидации типа товара
function validateType(type) {
    if (!type || type.trim() === '') {
        return 'Выберите или введите тип товара';
    }
    
    const trimmedType = type.trim();
    
    if (trimmedType.length < 2) {
        return 'Тип товара должен содержать минимум 2 символа';
    }
    
    if (trimmedType.length > 50) {
        return 'Тип товара не может быть длиннее 50 символов';
    }
    
    return null;
}

// Загрузка типов
async function loadTypes() {
    try {
        const response = await fetch(`${API_URL}/types`);
        if (!response.ok) throw new Error('Failed to load types');
        types = await response.json();
        
        updateTypeFilters();
        updateTypeSelect();
    } catch (error) {
        showNotification('Ошибка загрузки типов', 'error');
    }
}

async function loadProducts() {
    const content = document.getElementById('content');
    content.innerHTML = '<div class="loading">Загрузка...</div>';

    try {
        const url = currentType 
            ? `${API_URL}/products?type=${encodeURIComponent(currentType)}`
            : `${API_URL}/products`;
        
        console.log('Загрузка товаров с URL:', url);
        
        const response = await fetch(url);
        
        if (!response.ok) {
            content.innerHTML = '<div class="error">Ошибка загрузки товаров</div>';
            return;
        }
        
        const products = await response.json();
        console.log('Получены товары:', products);
        
        if (!products || products.length === 0) {
            content.innerHTML = '<div class="empty-state">Товары не найдены</div>';
            return;
        }
        
        renderProducts(products);
        
    } catch (error) {
        console.error('Ошибка загрузки товаров:', error);
        content.innerHTML = '<div class="error">Ошибка загрузки товаров. Проверьте подключение к серверу.</div>';
    }
}

// Отрисовка товаров
function renderProducts(products) {
    const content = document.getElementById('content');
    
    if (!products || products.length === 0) {
        content.innerHTML = '<div class="empty-state">Товары не найдены</div>';
        return;
    }

    let html = '<div class="products-grid">';
    
    products.forEach(product => {
        const dillerPrice = Number(product.price_diller).toLocaleString('ru-RU', {
            minimumFractionDigits: 0,
            maximumFractionDigits: 2
        });
        
        const retailPrice = Number(product.price_retail).toLocaleString('ru-RU', {
            minimumFractionDigits: 0,
            maximumFractionDigits: 2
        });
        
        const imageSrc = product.photo 
            ? `data:image/jpeg;base64,${product.photo}`
            : 'https://via.placeholder.com/300x200?text=No+Image';

        html += `
            <div class="product-card">
                <img class="product-image" src="${imageSrc}" alt="${product.name}" 
                     onerror="this.src='https://via.placeholder.com/300x200?text=Error'">
                <div class="product-info">
                    <div class="product-type">${product.type_product || 'Без типа'}</div>
                    <div class="product-name">${product.name}</div>
                    <div class="product-prices">
                        <span class="price-diller">Опт: ${dillerPrice}₽</span>
                        <span class="price-retail">${retailPrice}₽</span>
                    </div>
                    <div class="product-quantity">В наличии: ${product.quantity.toLocaleString('ru-RU')} шт</div>
                </div>
            </div>
        `;
    });

    html += '</div>';
    content.innerHTML = html;
}

// Обновление фильтров
function updateTypeFilters() {
    const container = document.getElementById('typeFilters');
    
    container.innerHTML = '<button class="type-btn active" onclick="filterByType(\'\')">Все товары</button>';
    
    types.forEach(type => {
        const btn = document.createElement('button');
        btn.className = 'type-btn';
        btn.textContent = type.type;
        btn.onclick = () => filterByType(type.type);
        container.appendChild(btn);
    });
}

// Фильтрация по типу
function filterByType(type) {
    currentType = type;
    
    document.querySelectorAll('.type-btn').forEach(btn => {
        btn.classList.remove('active');
        if ((type === '' && btn.textContent === 'Все товары') || btn.textContent === type) {
            btn.classList.add('active');
        }
    });
    
    loadProducts();
}

// Модальное окно
function openModal() {
    document.getElementById('productModal').classList.add('active');
    document.getElementById('formError').style.display = 'none';
    document.getElementById('productForm').reset();
    document.getElementById('photoPreview').innerHTML = '';
    
    switchTypeMode('select');
    document.getElementById('productTypeSelect').value = '';
    document.getElementById('productTypeInput').value = '';
    document.getElementById('productType').value = '';
}

function closeModal() {
    document.getElementById('productModal').classList.remove('active');
}

// Переключение режимов
function switchTypeMode(mode) {
    const selectTab = document.getElementById('selectTab');
    const inputTab = document.getElementById('inputTab');
    const selectMode = document.getElementById('selectMode');
    const inputMode = document.getElementById('inputMode');
    
    if (mode === 'select') {
        selectTab.classList.add('active');
        inputTab.classList.remove('active');
        selectMode.style.display = 'block';
        inputMode.style.display = 'none';
        
        document.getElementById('productType').value = document.getElementById('productTypeSelect').value;
    } else {
        selectTab.classList.remove('active');
        inputTab.classList.add('active');
        selectMode.style.display = 'none';
        inputMode.style.display = 'block';
        
        document.getElementById('productType').value = document.getElementById('productTypeInput').value;
    }
}

// Обновление select с типами
function updateTypeSelect() {
    const select = document.getElementById('productTypeSelect');
    select.innerHTML = '<option value="">Выберите тип</option>';
    
    types.forEach(type => {
        const option = document.createElement('option');
        option.value = type.type;
        option.textContent = type.type;
        select.appendChild(option);
    });
}

// Конвертация файла в base64
function fileToBase64(file) {
    return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.readAsDataURL(file);
        reader.onload = () => resolve(reader.result);
        reader.onerror = error => reject(error);
    });
}

// Отправка формы с валидацией
async function submitForm(e) {
    e.preventDefault();

    document.getElementById('formError').style.display = 'none';

    const typeValue = document.getElementById('productType').value;
    const typeError = validateType(typeValue);
    if (typeError) {
        showError(typeError);
        return;
    }

    const nameValue = document.getElementById('productName').value;
    const nameError = validateName(nameValue);
    if (nameError) {
        showError(nameError);
        return;
    }

    const dillerPrice = parseFloat(document.getElementById('priceDiller').value);
    const dillerError = validatePrice(dillerPrice, 'Оптовая цена');
    if (dillerError) {
        showError(dillerError);
        return;
    }

    const retailPrice = parseFloat(document.getElementById('priceRetail').value);
    const retailError = validatePrice(retailPrice, 'Розничная цена');
    if (retailError) {
        showError(retailError);
        return;
    }

    if (retailPrice < dillerPrice) {
        showError('Розничная цена не может быть меньше оптовой');
        return;
    }

    const quantity = parseInt(document.getElementById('quantity').value);
    const quantityError = validateQuantity(quantity);
    if (quantityError) {
        showError(quantityError);
        return;
    }

    const file = document.getElementById('productPhoto').files[0];
    if (!file) {
        showError('Выберите изображение');
        return;
    }

    if (file.size > MAX_FILE_SIZE) {
        showError(`Файл слишком большой. Максимальный размер: ${MAX_FILE_SIZE / 1024 / 1024} МБ`);
        return;
    }

    try {
        const notification = showNotification('Обработка изображения...', 'info', true);

        const photoBase64 = await compressImage(file, MAX_IMAGE_WIDTH, JPEG_QUALITY);
        
        notification.textContent = 'Отправка данных...';

        const productData = {
            type_product: typeValue.trim(),
            name: nameValue.trim(),
            price_diller: dillerPrice,
            price_retail: retailPrice,
            quantity: quantity,
            photo: photoBase64
        };

        const dataSize = new Blob([JSON.stringify(productData)]).size;
        console.log('Размер отправляемых данных:', Math.round(dataSize / 1024), 'КБ');
        
        if (dataSize > MAX_FILE_SIZE) {
            throw new Error('Слишком большой объем данных после сжатия');
        }

        const response = await fetch(`${API_URL}/products`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(productData)
        });

        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.details || 'Ошибка создания товара');
        }

        notification.remove();
        showNotification('Товар успешно создан!', 'success');
        closeModal();
        loadProducts(); 
        loadTypes();
        
    } catch (error) {
        showError(error.message);
    }
}

// Показ ошибки в форме
function showError(message) {
    const errorDiv = document.getElementById('formError');
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    
    setTimeout(() => {
        errorDiv.style.display = 'none';
    }, 5000);
}

// Улучшенные уведомления
function showNotification(message, type = 'success', persistent = false) {
    const notification = document.createElement('div');
    notification.className = `notification ${type}`;
    notification.textContent = message;
    document.body.appendChild(notification);
    
    if (!persistent) {
        setTimeout(() => {
            notification.remove();
        }, 3000);
    }
    
    return notification;
}