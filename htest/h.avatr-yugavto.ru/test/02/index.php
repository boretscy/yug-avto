<?php
    function e($str){
        return htmlspecialchars($str, ENT_QUOTES, "UTF-8");
    }

    $responseMessage = "";
    $showForm = true;

    if ($_SERVER["REQUEST_METHOD"] === "POST") {
        $fio              = trim($_POST["fio"] ?? "");
        $email            = trim($_POST["email"] ?? "");
        $phone            = trim($_POST["phone"] ?? "");
        $birth            = trim($_POST["birth"] ?? "");
        $password         = $_POST["password"] ?? "";
        $confirmPassword  = $_POST["confirmPassword"] ?? "";
        $consent          = isset($_POST["consent"]);

        $errors = [];

        if (!preg_match('/^[А-Яа-яЁё\s]+$/u', $fio)) {
            $errors[] = "ФИО должно содержать только русские буквы и пробелы.";
        }

        if (!filter_var($email, FILTER_VALIDATE_EMAIL)) {
            $errors[] = "Неверный формат email.";
        }

        if (!preg_match('/^\+7\(\d{3}\)\d{3}-\d{2}-\d{2}$/', $phone)) {
            $errors[] = "Телефон должен быть в формате +7(999)999-99-99.";
        }

        if ($birth !== "" && !preg_match('/^\d{2}\.\d{2}\.\d{4}$/', $birth)) {
            $errors[] = "Дата рождения должна быть в формате ДД.ММ.ГГГГ или пустой.";
        }

        if (
            !preg_match('/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^\w\s]).{12,}$/', $password)
        ) {
            $errors[] = "Пароль должен содержать минимум 12 символов, включая заглавные, строчные, цифры и спецсимволы.";
        }

        if ($password !== $confirmPassword) {
            $errors[] = "Пароли не совпадают.";
        }

        if (!$consent) {
            $errors[] = "Необходимо согласие с условиями.";
        }

        if (empty($errors)) {
            $data = [
                "full_name" => $fio,
                "email"     => $email,
                "phone"     => $phone,
                "birthdate" => $birth,
                "password"  => $password,
            ];

            $ch = curl_init("https://apps.yug-avto.ru/API/get/testpoint");
            curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
            curl_setopt($ch, CURLOPT_POST, true);
            curl_setopt($ch, CURLOPT_POSTFIELDS, json_encode($data));
            curl_setopt($ch, CURLOPT_HTTPHEADER, [
                "Content-Type: application/json",
            ]);
            curl_setopt($ch, CURLOPT_SSL_VERIFYPEER, false);
            curl_setopt($ch, CURLOPT_SSL_VERIFYHOST, false);

            $response = curl_exec($ch);
            $httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
            curl_close($ch);

            $result = json_decode($response, true);

            if (
                $response === false ||
                !is_array($result) ||
                !isset($result["status"])
            ) {
                $responseMessage = '
                    <p style="color: red;">Ошибка при обработке ответа от сервера.</p>
                ';
            } elseif ($result["status"] === true) {
                $responseMessage = '
                    <h2 style="color: green;">Успешно!</h2>
                    <p><strong>ФИО:</strong> ' . e($fio) . '</p>
                    <p><strong>Email:</strong> ' . e($email) . '</p>
                    <p><strong>Телефон:</strong> ' . e($phone) . '</p>
                    <p><strong>Дата рождения:</strong> ' . e($birth) . '</p>
                ';
                $showForm = false;
            } else {
                $responseMessage = '
                    <h2 style="color: red;">Ошибка!</h2>
                    <p><strong>ФИО:</strong> ' . e($fio) . '</p>
                    <p><strong>Email:</strong> ' . e($email) . '</p>
                    <p><strong>Телефон:</strong> ' . e($phone) . '</p>
                    <p><strong>Дата рождения:</strong> ' . e($birth) . '</p>
                ';
                $showForm = false;
            }
        } else {
            $responseMessage = '<ul style="color: red;">';
            foreach ($errors as $error) {
                $responseMessage .= '<li>' . e($error) . '</li>';
            }
            $responseMessage .= '</ul>';
        }
    }
?>


<!DOCTYPE html>
<html lang="ru">
    <head>
        <meta charset="UTF-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1.0" />
        <title>Тестовое задание - Ложкин Д.О.</title>
        <style>
            body {
                font-family: Arial, sans-serif;
                margin: 0;
                padding: 0;
            }
            header,
            section {
                padding: 1rem;
            }
            .container {
                padding: 0 15px;
            }
            .header {
                display: flex;
                align-items: center;
                justify-content: space-between;
                padding: 10px 20px;
                background-color: #282c34;
                color: white;
                font-family: Arial, sans-serif;
            }

            .header__logo {
                font-weight: bold;
                font-size: 24px;
            }

            .header__nav {
                display: flex;
                gap: 15px;
            }

            .header__link {
                color: white;
                text-decoration: none;
                font-weight: 500;
            }

            .header__link:hover {
                text-decoration: underline;
            }

            .header__btn {
                background-color: #61dafb;
                border: none;
                padding: 8px 15px;
                border-radius: 4px;
                cursor: pointer;
                font-weight: bold;
            }

            .header__btn:hover {
                background-color: #21a1f1;
            }

            .hero-section {
                background: linear-gradient(135deg, #61dafb 0%, #282c34 100%);
                color: white;
                text-align: center;
                font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
                box-shadow: inset 0 0 30px rgba(0, 0, 0, 0.3);
                margin: 0 auto;
                height: 50vh;
                display: flex;
                flex-direction: column;
                justify-content: center;
            }

            .hero-title {
                font-size: 3rem;
                margin-bottom: 15px;
                text-shadow: 1px 1px 3px rgba(0, 0, 0, 0.5);
            }

            .hero-subtitle {
                font-size: 1.5rem;
                margin-bottom: 30px;
                font-weight: 300;
                text-shadow: 1px 1px 2px rgba(0, 0, 0, 0.4);
            }

            .hero-btn {
                background-color: #21a1f1;
                border: none;
                padding: 14px 30px;
                border-radius: 30px;
                font-size: 1.1rem;
                font-weight: 600;
                color: white;
                cursor: pointer;
                box-shadow: 0 5px 15px rgba(33, 161, 241, 0.4);
                transition: background-color 0.3s ease, box-shadow 0.3s ease;
            }

            .hero-btn:hover {
                background-color: #1a81c1;
                box-shadow: 0 8px 20px rgba(26, 129, 193, 0.6);
            }

            .hero-btn:active {
                transform: scale(0.98);
            }

            .grid-wrapper {
                display: grid;
                gap: 1.2rem;
                padding: 1rem;
                /* для плавного адаптива */
                grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
            }

            .box {
                background: #61dafb; /* яркий цвет из темы */
                color: #1a1a1a;
                padding: 1.5rem;
                border-radius: 10px;
                text-align: left;
                box-shadow: 0 4px 12px rgba(97, 218, 251, 0.3);
                transition: transform 0.3s ease, box-shadow 0.3s ease;
                cursor: default;
            }

            .box:hover {
                transform: translateY(-5px);
                box-shadow: 0 8px 20px rgba(97, 218, 251, 0.5);
            }

            .box h3 {
                margin-top: 0;
                margin-bottom: 0.8rem;
                color: #0b3d91;
                font-weight: 700;
                text-shadow: 1px 1px 2px rgba(255, 255, 255, 0.5);
            }

            .box ol,
            .box ul {
                margin: 0;
                padding-left: 1.4rem;
                color: #0b3d91;
                font-weight: 500;
                line-height: 1.4;
            }

            .box ul {
                list-style-type: disc;
            }

            .box ol {
                list-style-type: decimal;
            }

            /* --- Мадальное окно и форма --- */
            .modal-overlay {
                position: fixed;
                top: 0;
                left: 0;
                width: 100vw;
                height: 100vh;
                background: rgba(0, 0, 0, 0.5);
                backdrop-filter: blur(5px);
                opacity: 0;
                pointer-events: none;
                transition: opacity 0.3s ease;
                z-index: 1000;
                display: flex;
                justify-content: flex-start; 
            }

            .modal-overlay.active {
                opacity: 1;
                pointer-events: auto;
            }

            body.modal-open > *:not(.modal-overlay) {
                filter: blur(5px);
                pointer-events: none;
                user-select: none;
                transition: filter 0.3s ease;
            }

            .modal {
                background: #fff;
                height: 100vh; 
                max-width: 25vw; 
                width: 100%; 
                box-shadow: 2px 0 15px rgba(0, 0, 0, 0.3);
                position: relative;
                transform: translateX(-100%);
                transition: transform 0.4s cubic-bezier(0.4, 0, 0.2, 1);
                display: flex;
                flex-direction: column;
                padding: 20px;
                overflow-y: auto;
                font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
                color: #1a1a1a;
            }

            .modal.show {
                transform: translateX(0);
            }

            .close-btn {
                align-self: flex-end;
                background: #2176f7;
                border: none;
                color: white;
                font-weight: 700;
                padding: 8px 14px;
                border-radius: 8px;
                cursor: pointer;
                transition: background-color 0.3s ease;
                user-select: none;
            }

            .close-btn:hover {
                background: #125ab3;
            }

            form#registrationForm {
                display: flex;
                flex-direction: column;
                gap: 15px;
                margin-top: 20px;
            }

            form#registrationForm label {
                display: flex;
                flex-direction: column;
                font-weight: 600;
                font-size: 14px;
                color: #0b3d91;
            }

            form#registrationForm input[type="text"],
            form#registrationForm input[type="email"],
            form#registrationForm input[type="tel"],
            form#registrationForm input[type="password"] {
                margin-top: 6px;
                padding: 10px 12px;
                border: 2px solid #61dafb;
                border-radius: 8px;
                font-size: 14px;
                transition: border-color 0.3s ease, box-shadow 0.3s ease;
            }

            form#registrationForm input[type="text"]:focus,
            form#registrationForm input[type="email"]:focus,
            form#registrationForm input[type="tel"]:focus,
            form#registrationForm input[type="password"]:focus {
                border-color: #2176f7;
                box-shadow: 0 0 6px rgba(33, 118, 247, 0.5);
                outline: none;
            }

            form#registrationForm label input[type="checkbox"] {
                margin-right: 8px;
                transform: scale(1.2);
                cursor: pointer;
                vertical-align: middle;
            }

            form#registrationForm label:nth-last-child(2) {
                flex-direction: row;
                align-items: center;
                font-weight: 500;
                font-size: 13px;
                color: #333;
            }

            .error-message {
                margin-top: 4px;
                font-size: 12px;
                color: #d93025;
                min-height: 18px;
                font-weight: 600;
            }

            .submit-btn {
                margin-top: 20px;
                background-color: #21a1f1;
                color: white;
                font-weight: 700;
                font-size: 16px;
                border: none;
                padding: 12px 0;
                border-radius: 30px;
                cursor: pointer;
                box-shadow: 0 5px 15px rgba(33, 161, 241, 0.4);
                transition: background-color 0.3s ease, box-shadow 0.3s ease;
            }

            .submit-btn:disabled {
                background-color: #a5c9f9;
                cursor: not-allowed;
                box-shadow: none;
            }

            .submit-btn:not(:disabled):hover {
                background-color: #1a81c1;
                box-shadow: 0 8px 20px rgba(26, 129, 193, 0.6);
            }

            .submit-btn:active:not(:disabled) {
                transform: scale(0.98);
            }

             /* Медиазапросы для сетки */

            @media (min-width: 1366px) {
                .grid-wrapper {
                    grid-template-columns: repeat(4, 1fr);
                }
            }
            @media (min-width: 1024px) and (max-width: 1365px) {
                .grid-wrapper {
                    grid-template-columns: repeat(3, 1fr);
                }
            }
            @media (min-width: 786px) and (max-width: 1023px) {
                .grid-wrapper {
                    grid-template-columns: repeat(2, 1fr);
                }
            }
            @media (max-width: 785px) {
                .grid-wrapper {
                    grid-template-columns: 1fr;
                }
            }
        </style>
    </head>
    <body>
        <header class="header">
            <div class="header__logo">Тестовое лого</div>
            <nav class="header__nav">
                <a href="#" class="header__link">Главная</a>
                <a href="#" class="header__link">О нас</a>
                <a href="#" class="header__link">Контакты</a>
            </nav>
            <button class="header__btn">Кнопка</button>
        </header>

        <section class="hero-section">
            <div class="hero-content">
                <h1 class="hero-title">Тестовое задание - Ложкин Д.О.</h1>
                <h2 class="hero-subtitle">Lorem Ipsum is simply dummy text of the printing and typesetting</h2>
                <button class="open-modal-btn hero-btn">Регистрация</button>
            </div>
        </section>

        <section>
            <div class="container">
                <div class="grid-wrapper">
                    <div class="box">
                        <h3>Блок 1</h3>
                        <ol>
                            <li>Пункт 1</li>
                            <li>Пункт 2</li>
                            <li>Пункт 3</li>
                        </ol>
                    </div>
                    <div class="box">
                        <h3>Блок 2</h3>
                        <ul>
                            <li>Элемент A</li>
                            <li>Элемент B</li>
                            <li>Элемент C</li>
                        </ul>
                    </div>
                    <div class="box">
                        <h3>Блок 3</h3>
                        <ol>
                            <li>Первый</li>
                            <li>Второй</li>
                            <li>Третий</li>
                        </ol>
                    </div>
                    <div class="box">
                        <h3>Блок 4</h3>
                        <ul>
                            <li>Apple</li>
                            <li>Banana</li>
                            <li>Cherry</li>
                        </ul>
                    </div>
                    <div class="box">
                        <h3>Блок 5</h3>
                        <ol>
                            <li>Задача 1</li>
                            <li>Задача 2</li>
                            <li>Задача 3</li>
                        </ol>
                    </div>
                    <div class="box">
                        <h3>Блок 6</h3>
                        <ul>
                            <li>Элемент X</li>
                            <li>Элемент Y</li>
                            <li>Элемент Z</li>
                        </ul>
                    </div>
                </div>
            </div>
        </section>

        <?php if ($showForm): ?>

        <div class="modal-overlay" id="modalOverlay">
            <div class="modal" id="modal">
                <button class="close-btn" onclick="closeModal()">Закрыть</button>

                <?php if ($responseMessage): ?>
                <div><?= $responseMessage ?></div>
                <?php endif; ?>

                <form id="registrationForm" action="" method="POST" novalidate>
                    <label>
                        ФИО <input type="text" id="fio" name="fio" placeholder="Введите ФИО" required value="<?= e($_POST["fio"] ?? "") ?>" />
                        <div class="error-message" id="error-fio"></div>
                    </label>

                    <label>
                        Email <input type="email" id="email" name="email" placeholder="example@mail.com" required value="<?= e($_POST["email"] ?? "") ?>" />
                        <div class="error-message" id="error-email"></div>
                    </label>

                    <label>
                        Телефон <input type="tel" id="phone" name="phone" placeholder="+7(___)___-__-__" required value="<?= e($_POST["phone"] ?? "") ?>" />
                        <div class="error-message" id="error-phone"></div>
                    </label>

                    <label>
                        Дата рождения <input type="text" id="birth" name="birth" placeholder="ДД.ММ.ГГГГ" value="<?= e($_POST["birth"] ?? "") ?>" />
                        <div class="error-message" id="error-birth"></div>
                    </label>

                    <label>
                        Пароль
                        <input type="password" id="password" name="password" placeholder="Введите пароль" required />
                        <div class="error-message" id="error-password"></div>
                    </label>

                    <label>
                        Подтверждение пароля
                        <input type="password" id="confirmPassword" name="confirmPassword" placeholder="Повторите пароль" required />
                        <div class="error-message" id="error-confirmPassword"></div>
                    </label>

                    <label>
                        <input type="checkbox" id="consent" name="consent" required
                        <?= isset(
                            $_POST["consent"]
                        )
                            ? "checked"
                            : "" ?>
                        /> 
                        Согласен с условиями
                    </label>

                    <button type="submit" class="submit-btn" disabled>Отправить</button>
                </form>
            </div>
        </div>
        <?php else: ?>
        <div style="text-align: center; margin: 2rem;"><?= $responseMessage ?></div>
        <?php endif; ?>

        <script>
            const modalOverlay = document.getElementById("modalOverlay");
            const modal = document.getElementById("modal");
            const openBtn = document.querySelector(".open-modal-btn");
            const form = document.getElementById("registrationForm");

            if (openBtn) {
                openBtn.addEventListener("click", () => {
                    modalOverlay.classList.add("active");
                    modal.classList.add("show");
                });
            }

            function closeModal() {
                modal.classList.remove("show");
                setTimeout(() => modalOverlay.classList.remove("active"), 300);
            }

            // Элементы формы
            const inputs = {
                fio: form?.querySelector("#fio"),
                email: form?.querySelector("#email"),
                phone: form?.querySelector("#phone"),
                birth: form?.querySelector("#birth"),
                password: form?.querySelector("#password"),
                confirmPassword: form?.querySelector("#confirmPassword"),
                consent: form?.querySelector("#consent"),
            };

            const errorMessages = {
                fio: "Введите ФИО кириллицей",
                email: "Введите корректный email",
                phone: "Введите телефон в формате +7(XXX)XXX-XX-XX",
                birth: "Введите дату в формате ДД.ММ.ГГГГ или оставьте пустой",
                password: "Пароль должен содержать заглавные, строчные, цифры и символы (мин. 12)",
                confirmPassword: "Пароли не совпадают",
                consent: "Вы должны дать согласие",
            };

            // Валидация
            const validators = {
                fio: (v) => /^[А-Яа-яЁё\s]+$/.test(v.trim()),
                email: (v) => /^\S+@\S+\.\S+$/.test(v),
                phone: (v) => /^\+7\(\d{3}\)\d{3}-\d{2}-\d{2}$/.test(v),
                birth: (v) => /^\d{2}\.\d{2}\.\d{4}$/.test(v) || v === "",
                password: (v) => /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^\w\s]).{12,}$/.test(v),
                confirmPassword: () => inputs.password.value === inputs.confirmPassword.value,
                consent: () => inputs.consent.checked,
            };

            const applyValidation = () => {
                let valid = true;
                for (let key in validators) {
                    const el = inputs[key];
                    if (!el) continue;

                    const isValid = typeof validators[key] === "function" ? validators[key](el.value) : true;

                    el.classList.toggle("valid", isValid);
                    el.classList.toggle("invalid", !isValid);

                    const errorEl = document.getElementById(`error-${key}`);
                    if (errorEl) {
                        errorEl.textContent = isValid ? "" : errorMessages[key];
                    }

                    if (!isValid) valid = false;
                }

                const submitBtn = form.querySelector(".submit-btn");
                submitBtn.disabled = !valid;
            };

            Object.keys(inputs).forEach((key) => {
                const input = inputs[key];
                if (!input) return;
                if (input.type !== "checkbox") {
                    input.addEventListener("blur", applyValidation);
                } else {
                    input.addEventListener("change", applyValidation);
                }
            });

            inputs.phone?.addEventListener("input", () => {
                let val = inputs.phone.value.replace(/\D/g, "").slice(0, 11);
                inputs.phone.value = `+7(${val.slice(1, 4)}${val.length >= 4 ? ")" : ""}${val.slice(4, 7)}${val.length >= 7 ? "-" : ""}${val.slice(7, 9)}${val.length >= 9 ? "-" : ""}${val.slice(9, 11)}`;
            });

            inputs.birth?.addEventListener("input", () => {
                let val = inputs.birth.value.replace(/\D/g, "").slice(0, 8);
                if (val.length >= 5) inputs.birth.value = `${val.slice(0, 2)}.${val.slice(2, 4)}.${val.slice(4, 8)}`;
                else if (val.length >= 3) inputs.birth.value = `${val.slice(0, 2)}.${val.slice(2, 4)}`;
                else if (val.length >= 1) inputs.birth.value = val;
            });

            applyValidation();
        </script>
    </body>
</html>
