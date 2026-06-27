$(function () {
    const modal = $('#modal');
    const overlay = $('#overlay');
    const openModalBtn = $('#openModal');
    const closeModalBtn = $('#closeModal');
    const form = $('#registerForm');
    const submitBtn = form.find('button[type="submit"]');
    const resultDiv = $('#result');
    const resultModal = document.getElementById('resultModal');
    const resultTitle = document.getElementById('resultTitle');
    const resultData = document.getElementById('resultData');
    const resultOkButton = document.getElementById('resultOkButton');
    const closeResultModalBtn = document.getElementById('closeResultModal');

    function toggleModal() {
        modal.toggleClass('show');
        modal.toggleClass('hidden');
        overlay.toggleClass('hidden');
        document.body.style.overflow = 'hidden';
    }

    openModalBtn.on('click', () => toggleModal(true));
    closeModalBtn.on('click', () => {
        toggleModal(false);
        document.body.style.overflow = 'auto';
    })
    overlay.on('click', () => {
        toggleModal(false);
        document.body.style.overflow = 'auto';
    });

    // Маски ввода
    $('input[name="phone"]').mask('+7 (000) 000-00-00');
    $('input[name="birth"]').mask('00.00.0000');

    function validateField(input) {
        const name = input.attr('name');
        const value = input.val().trim();
        let valid = true;

        switch (name) {
            case 'fio':
                valid = /^[А-Яа-яЁё\s]+$/.test(value);
                break;
            case 'email':
                valid = /^[\w.-]+@[\w.-]+\.[a-z]{2,}$/i.test(value);
                break;
            case 'phone':
                valid = value.length === 18;
                break;
            case 'password':
                valid = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^\w\s]).{12,}$/.test(value);
                break;
            case 'confirmPassword':
                valid = value === form.find('input[name="password"]').val();
                break;
            case 'agree':
                valid = input.is(':checked');
                break;
        }

        input.toggleClass('valid', valid);
        input.toggleClass('invalid', !valid);
        return valid;
    }

    form.find('input').on('blur change', function () {
        validateField($(this));
        checkFormValidity();
    });

    function checkFormValidity() {
        let allValid = true;
        form.find('input[required]').each(function () {
            if (!validateField($(this))) allValid = false;
        });
        submitBtn.prop('disabled', !allValid);
    }

    form.on('submit', function (e) {
        e.preventDefault();
        submitBtn.prop('disabled', true);
        resultDiv.text('');

        const data = {
            fio: form.find('input[name="fio"]').val(),
            email: form.find('input[name="email"]').val(),
            phone: form.find('input[name="phone"]').val(),
            birth: form.find('input[name="birth"]').val(),
        };

        function showResultModal(title, data) {
            resultTitle.textContent = title;
            resultData.innerHTML = data;
            resultModal.classList.add('show');
        }

        function closeResultModal() {
            resultModal.classList.remove('show');
        }
        closeResultModalBtn.addEventListener('click', closeResultModal);
        resultOkButton.addEventListener('click', closeResultModal);

        $.post('https://apps.yug-avto.ru/API/get/testpoint', data, function (res) {
            const response = JSON.parse(res)

            if (response.status) {
                const successData = `
                    <p><strong>ФИО:</strong> ${data.fio}</p>
                    <p><strong>Email:</strong> ${data.email}</p>
                    ${data.phone ? `<p><strong>Телефон:</strong> ${data.phone}</p>` : ''}
                    <p><strong>Дата рождения:</strong> ${data.birth}</p>
                `;
                showResultModal('Регистрация успешна!', successData);
                form[0].reset();
                form.find('input').removeClass('valid invalid');
                submitBtn.prop('disabled', true);
                toggleModal(false);
                document.body.style.overflow = 'auto';
            } else {
                toggleModal(false);
                document.body.style.overflow = 'auto';
                showResultModal('Ошибка регистрации', '<p>Произошла ошибка при отправке данных. Пожалуйста, попробуйте позже.</p>');
            }
        });
    });
});