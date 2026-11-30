'use strict';

// Расчёт скидки на странице товара
const discountProduct = selectedInstrument || instruments[0];
const discountAmount = calculateDiscount(discountProduct);

if (discountAmount > 0) {
  const originalPrice = formatPrice(discountProduct.price);
  const savings = formatPrice(discountAmount);
  const finalPrice = formatInstrumentPrice(discountProduct);
  document.getElementById('product-discount-label').textContent =
    'Скидка ' + discountProduct.discountPercent + '%';
  document.getElementById('product-discount-calculation').textContent =
    originalPrice + ' − ' + savings + ' = ' + finalPrice;
  document.getElementById('product-discount').hidden = false;
}
