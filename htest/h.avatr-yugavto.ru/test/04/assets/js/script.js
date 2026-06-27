const openModalBtn = document.getElementById('openModal');
const closeModalBtn = document.getElementById('closeModal');
const overlay = document.getElementById('overlay');
const modal = document.getElementById('modal');
const form = document.getElementById('registration-form');
const submitBtn = document.getElementById('submitBtn');
const formMessage = document.getElementById('form-message');

const fioInput = document.getElementById('fio');
const emailInput = document.getElementById('email');
const phoneInput = document.getElementById('phone');
const birthdateInput = document.getElementById('birthdate');
const passwordInput = document.getElementById('password');
const confirmPasswordInput = document.getElementById('confirmPassword');
const consentCheckbox = document.getElementById('consent');

const validityState = {
  fio: false,
  email: false,
  phone: false,
  birthdate: false,
  password: false,
  confirmPassword: false,
  consent: false
};

openModalBtn.addEventListener('click', () => {
  overlay.classList.add('active');
  modal.classList.add('active');
  modal.setAttribute('aria-hidden', 'false');
});

function closeModal() {
  overlay.classList.remove('active');
  modal.classList.remove('active');
  modal.setAttribute('aria-hidden', 'true');
  resetForm();
}
closeModalBtn.addEventListener('click', closeModal);
overlay.addEventListener('click', closeModal);

function resetForm() {
  form.reset();
  formMessage.style.display = 'none';
  formMessage.textContent = '';
  Object.keys(validityState).forEach(key => (validityState[key] = false));
  const inputs = form.querySelectorAll('input');
  inputs.forEach(input => {
    input.classList.remove('valid', 'invalid');
  });
  submitBtn.disabled = true;
}

function updateSubmitButtonState() {
  const allValid = Object.values(validityState).every(Boolean);
  submitBtn.disabled = !allValid;
}

fioInput.addEventListener('blur', () => {
  const value = fioInput.value.trim();
  const regex = /^[А-ЯЁ][а-яё]+(\s[А-ЯЁ][а-яё]+){1,2}$/; 
  if (regex.test(value)) {
    fioInput.classList.add('valid');
    fioInput.classList.remove('invalid');
    validityState.fio = true;
  } else {
    fioInput.classList.add('invalid');
    fioInput.classList.remove('valid');
    validityState.fio = false;
  }
  updateSubmitButtonState();
});

emailInput.addEventListener('blur', () => {
  const value = emailInput.value.trim();
  const regex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  if (regex.test(value)) {
    emailInput.classList.add('valid');
    emailInput.classList.remove('invalid');
    validityState.email = true;
  } else {
    emailInput.classList.add('invalid');
    emailInput.classList.remove('valid');
    validityState.email = false;
  }
  updateSubmitButtonState();
});

phoneInput.addEventListener('input', (e) => {
  let value = phoneInput.value.replace(/\D/g, '');
  if (value.startsWith('8')) {
    value = '7' + value.slice(1);
  }
  if (!value.startsWith('7')) {
    value = '7' + value;
  }
  if (value.length > 11) {
    value = value.slice(0, 11);
  }
  let formatted = '+7 ';
  if (value.length > 1) {
    formatted += '(' + value.slice(1, 4);
  }
  if (value.length >= 4) {
    formatted += ') ' + value.slice(4, 7);
  }
  if (value.length >= 7) {
    formatted += '-' + value.slice(7, 9);
  }
  if (value.length >= 9) {
    formatted += '-' + value.slice(9, 11);
  }
  phoneInput.value = formatted;
});
phoneInput.addEventListener('blur', () => {
  const value = phoneInput.value;
  const regex = /^\+7 \(\d{3}\) \d{3}-\d{2}-\d{2}$/;
  if (regex.test(value)) {
    phoneInput.classList.add('valid');
    phoneInput.classList.remove('invalid');
    validityState.phone = true;
  } else {
    phoneInput.classList.add('invalid');
    phoneInput.classList.remove('valid');
    validityState.phone = false;
  }
  updateSubmitButtonState();
});

birthdateInput.addEventListener('input', (e) => {
  let value = birthdateInput.value.replace(/\D/g, '');
  if (value.length > 8) {
    value = value.slice(0, 8);
  }
  let formatted = '';
  if (value.length <= 2) {
    formatted = value;
  } else if (value.length <= 4) {
    formatted = value.slice(0, 2) + '.' + value.slice(2);
  } else {
    formatted =
      value.slice(0, 2) +
      '.' +
      value.slice(2, 4) +
      '.' +
      value.slice(4, 8);
  }
  birthdateInput.value = formatted;
});
birthdateInput.addEventListener('blur', () => {
  const value = birthdateInput.value;
  const regex = /^(0[1-9]|[12]\d|3[01])\.(0[1-9]|1[0-2])\.(19|20)\d{2}$/;
  if (regex.test(value)) {
    const parts = value.split('.');
    const day = parseInt(parts[0], 10);
    const month = parseInt(parts[1], 10) - 1;
    const year = parseInt(parts[2], 10);
    const dateObj = new Date(year, month, day);
    if (
      dateObj.getFullYear() === year &&
      dateObj.getMonth() === month &&
      dateObj.getDate() === day
    ) {
      birthdateInput.classList.add('valid');
      birthdateInput.classList.remove('invalid');
      validityState.birthdate = true;
    } else {
      birthdateInput.classList.add('invalid');
      birthdateInput.classList.remove('valid');
      validityState.birthdate = false;
    }
  } else {
    birthdateInput.classList.add('invalid');
    birthdateInput.classList.remove('valid');
    validityState.birthdate = false;
  }
  updateSubmitButtonState();
});

passwordInput.addEventListener('blur', () => {
  const value = passwordInput.value;
  const lengthValid = value.length >= 12;
  const digitValid = /\d/.test(value);
  const upperValid = /[A-Z]/.test(value);
  const lowerValid = /[a-z]/.test(value);
  const symbolValid = /[^A-Za-z0-9]/.test(value);
  if (lengthValid && digitValid && upperValid && lowerValid && symbolValid) {
    passwordInput.classList.add('valid');
    passwordInput.classList.remove('invalid');
    validityState.password = true;
  } else {
    passwordInput.classList.add('invalid');
    passwordInput.classList.remove('valid');
    validityState.password = false;
  }
  // Если подтверждение пароля уже заполнено, проверить его ещё раз
  if (confirmPasswordInput.value.trim() !== '') {
    confirmPasswordInput.dispatchEvent(new Event('blur'));
  }
  updateSubmitButtonState();
});

confirmPasswordInput.addEventListener('blur', () => {
  const pwdValue = passwordInput.value;
  const confirmValue = confirmPasswordInput.value;
  if (
    confirmValue === pwdValue &&
    validityState.password &&
    confirmValue !== ''
  ) {
    confirmPasswordInput.classList.add('valid');
    confirmPasswordInput.classList.remove('invalid');
    validityState.confirmPassword = true;
  } else {
    confirmPasswordInput.classList.add('invalid');
    confirmPasswordInput.classList.remove('valid');
    validityState.confirmPassword = false;
  }
  updateSubmitButtonState();
});

consentCheckbox.addEventListener('change', () => {
  validityState.consent = consentCheckbox.checked;
  updateSubmitButtonState();
});

form.addEventListener('submit', (e) => {
  e.preventDefault();
  submitBtn.disabled = true;
  formMessage.style.display = 'none';
  formMessage.textContent = '';

  const formData = {
    fio: fioInput.value.trim(),
    email: emailInput.value.trim(),
    phone: phoneInput.value.trim(),
    birthdate: birthdateInput.value.trim(),
    password: passwordInput.value,
    consent: consentCheckbox.checked
  };

  fetch('https://apps.yug-avto.ru/API/get/testpoint', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify(formData)
  })
    .then((response) => response.json())
    .then((data) => {
      if (data.status === true) {
        // Успешная отправка
        formMessage.classList.remove('error');
        formMessage.classList.add('success');
        formMessage.innerHTML = `
          <p>Форма успешно отправлена!</p>
          <p><strong>Отправленные данные:</strong></p>
          <ul>
            <li>ФИО: ${formData.fio}</li>
            <li>Email: ${formData.email}</li>
            <li>Телефон: ${formData.phone}</li>
            <li>Дата рождения: ${formData.birthdate}</li>
          </ul>
        `;
        formMessage.style.display = 'block';
        setTimeout(() => {
          closeModal();
        }, 3000);
      } else {
        formMessage.classList.remove('success');
        formMessage.classList.add('error');
        formMessage.textContent =
          'Произошла ошибка при отправке. Пожалуйста, попробуйте снова.';
        formMessage.style.display = 'block';
        submitBtn.disabled = false;
      }
    })
    .catch(() => {
      formMessage.classList.remove('success');
      formMessage.classList.add('error');
      formMessage.textContent =
        'Не удалось отправить запрос. Проверьте соединение и повторите попытку.';
      formMessage.style.display = 'block';
      submitBtn.disabled = false;
    });
});