document.addEventListener('DOMContentLoaded', () => {
  const modalOverlay = document.getElementById('modalOverlay');
  const modal = document.getElementById('modal');
  const openModalBtn = document.getElementById('openModalBtn');
  const closeModalBtn = document.getElementById('closeModalBtn');
  const form = document.getElementById('registrationForm');
  const submitBtn = document.getElementById('submitBtn');

  // Отображение модального окна
  openModalBtn.addEventListener('click', () => {
    modalOverlay.style.display = 'block';
    setTimeout(() => modal.classList.add('active'), 10);
    document.body.style.overflow = 'hidden';
  });

   closeModalBtn.addEventListener('click', closeModal);
  modalOverlay.addEventListener('click', (e) => {
    if (e.target === modalOverlay) closeModal();
  });

  function closeModal() {
    modal.classList.remove('active');
    setTimeout(() => {
      modalOverlay.style.display = 'none';
      document.body.style.overflow = 'auto';
    }, 300);
  }

  // Валидация формы
  form.addEventListener('input', validateForm);
  form.addEventListener('blur', validateForm, true);

  function validateForm() {
    let isValid = true;

    // Валидация ФИО (кириллица и пробелы)
    const fullName = document.getElementById('fullName');
    const fullNameError = fullName.nextElementSibling;
    if (!/^[А-Яа-яЁё\s]+$/.test(fullName.value)) {
      fullName.classList.add('invalid');
      fullNameError.style.display = 'block';
      isValid = false;
    } else {
      fullName.classList.remove('invalid');
      fullName.classList.add('valid');
      fullNameError.style.display = 'none';
    }

    // Валидация Email
    const email = document.getElementById('email');
    const emailError = email.nextElementSibling;
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.value)) {
      email.classList.add('invalid');
      emailError.style.display = 'block';
      isValid = false;
    } else {
      email.classList.remove('invalid');
      email.classList.add('valid');
      emailError.style.display = 'none';
    }

    // Валидация пароля (12+ символов, цифра, буквы, спецсимвол)
    const password = document.getElementById('password');
    const passwordError = password.nextElementSibling;
    if (!/^(?=.*\d)(?=.*[a-z])(?=.*[A-Z])(?=.*[!@#$%^&*]).{12,}$/.test(password.value)) {
      password.classList.add('invalid');
      passwordError.style.display = 'block';
      isValid = false;
    } else {
      password.classList.remove('invalid');
      password.classList.add('valid');
      passwordError.style.display = 'none';
    }

    // Проверка совпадения паролей
    const confirmPassword = document.getElementById('confirmPassword');
    const confirmPasswordError = confirmPassword.nextElementSibling;
    if (password.value !== confirmPassword.value) {
      confirmPassword.classList.add('invalid');
      confirmPasswordError.style.display = 'block';
      isValid = false;
    } else {
      confirmPassword.classList.remove('invalid');
      confirmPassword.classList.add('valid');
      confirmPasswordError.style.display = 'none';
    }

    // Проверка чекбокса
    const agree = document.getElementById('agree');
    const agreeError = agree.parentElement.querySelector('.error-message');
    if (!agree.checked) {
      agreeError.style.display = 'block';
      isValid = false;
    } else {
      agreeError.style.display = 'none';
    }

    submitBtn.disabled = !isValid;
    return isValid;
  }

  
  // Маска для телефона
  const phoneInput = document.getElementById('phone');
  phoneInput.addEventListener('input', (e) => {
    let value = e.target.value.replace(/\D/g, '');
    let formattedValue = '+7 (';
    if (value.length > 1) {
      formattedValue += value.substring(1, Math.min(4, value.length));
    }
    if (value.length >= 4) {
      formattedValue += ') ' + value.substring(4, Math.min(7, value.length));
    }
    if (value.length >= 7) {
      formattedValue += '-' + value.substring(7, Math.min(9, value.length));
    }
    if (value.length >= 9) {
      formattedValue += '-' + value.substring(9, Math.min(11, value.length));
    }
    e.target.value = formattedValue;
  });

// Отправка формы
const API_URL = 'https://apps.yug-avto.ru/API/get/testpoint';
form.addEventListener('submit', async (e) => {
  e.preventDefault();
  
  if (!validateForm()) return;

  const data = {
    fullName: document.getElementById('fullName').value,
    phone: document.getElementById('phone').value,
    email: document.getElementById('email').value,
    birthDate: document.getElementById('birthDate').value,
    password: document.getElementById('password').value,
    confirmPassword: document.getElementById('confirmPassword').value,
    agree: document.getElementById('agree').checked
  };

  try {
    const response = await fetch(API_URL, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(data)
    });

    if (!response.ok) throw new Error('Нет ответа отклика от серевера');
    
    const result = await response.json();
    
    if (result.status === true) {
      alert('Успех! Данные отправлены.');
      closeModal();
      form.reset();
    } else {
      alert('Ошибка: ' + (result.error || 'Сервер отклонил данные'));
    }
  } catch (error) {
    alert('Ошибка сети: ' + error.message);
    console.error('Error:', error);
  }
});
});