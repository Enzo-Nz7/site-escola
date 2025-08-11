document.addEventListener('DOMContentLoaded', function() {

    // --- LÓGICA PARA O MENU MOBILE (HAMBÚRGUER) ---
    const menuToggle = document.querySelector('.menu-toggle');
    const mainNav = document.querySelector('.main-nav');

    if (menuToggle && mainNav) {
        menuToggle.addEventListener('click', function() {
            mainNav.classList.toggle('nav-active');
        });
    }

    // ***** CORREÇÃO AQUI *****
    // FAZ O MENU HAMBÚRGUER FECHAR AO CLICAR EM UM LINK
    const navLinks = document.querySelectorAll('.main-nav a');
    navLinks.forEach(link => {
        link.addEventListener('click', () => {
            if (mainNav.classList.contains('nav-active')) {
                mainNav.classList.remove('nav-active');
            }
        });
    });

    // --- LÓGICA PARA O ACORDEÃO DE DÚVIDAS FREQUENTES (FAQ) ---
    const faqQuestions = document.querySelectorAll('.faq-question');

    faqQuestions.forEach(question => {
        question.addEventListener('click', () => {
            const faqItem = question.closest('.faq-item');
            const answer = faqItem.querySelector('.faq-answer');
            
            faqItem.classList.toggle('active');

            if (faqItem.classList.contains('active')) {
                answer.style.maxHeight = answer.scrollHeight + "px";
            } else {
                answer.style.maxHeight = null;
            }
        });
    });

    // --- LÓGICA PARA O MODAL DE CRÉDITOS ---
    const modal = document.getElementById('credits-modal');
    const openBtn = document.getElementById('open-credits-modal');
    const closeBtn = document.getElementById('close-credits-modal');

    if (openBtn && modal) {
        openBtn.addEventListener('click', function(event) {
            event.preventDefault(); 
            modal.style.display = 'flex';
            setTimeout(() => {
                modal.classList.add('visible');
            }, 10);
        });
    }

    function closeModal() {
        if (modal) {
            modal.classList.remove('visible');
            setTimeout(() => {
                modal.style.display = 'none';
            }, 500);
        }
    }

    if (closeBtn) {
        closeBtn.addEventListener('click', closeModal);
    }

    window.addEventListener('click', function(event) {
        if (modal && event.target == modal) {
            closeModal();
        }
    });

    window.addEventListener('keydown', function(event) {
        if (event.key === 'Escape' && modal && modal.style.display === 'flex') {
            closeModal();
        }
    });

    // --- LÓGICA DO POP-UP DE BOAS-VINDAS (POR SESSÃO) ---
    const welcomePopup = document.getElementById('welcome-popup');
    const closePopupButton = document.getElementById('close-popup');
    const popupButton = document.querySelector('.popup-button');

    function closeWelcomePopup() {
        if (welcomePopup) {
            welcomePopup.style.display = 'none';
            sessionStorage.setItem('popupShown', 'true');
        }
    }

    if (sessionStorage.getItem('popupShown') !== 'true') {
        if (welcomePopup) {
            setTimeout(() => {
                welcomePopup.style.display = 'flex';
            }, 1000);
        }
    }

    if (closePopupButton) {
        closePopupButton.addEventListener('click', closeWelcomePopup);
    }
    
    if (popupButton) {
        popupButton.addEventListener('click', function() {
            sessionStorage.setItem('popupShown', 'true');
        });
    }

    if (welcomePopup) {
        welcomePopup.addEventListener('click', function(event) {
            if (event.target === welcomePopup) {
                closeWelcomePopup();
            }
        });
    }

    // --- LÓGICA PARA O FORMULÁRIO DE CONTATO INTELIGENTE ---
    const contactForm = document.querySelector('.contact-form');

    if (contactForm) {
        contactForm.addEventListener('submit', function(event) {
            event.preventDefault();

            const name = contactForm.querySelector('#name').value.trim();
            const email = contactForm.querySelector('#email').value.trim();
            const message = contactForm.querySelector('#message').value.trim();
            const submitButton = contactForm.querySelector('button[type="submit"]');

            if (name === '' || email === '' || message === '') {
                alert('Por favor, preencha todos os campos obrigatórios: Nome, Email e Mensagem.');
                return;
            }

            const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
            if (!emailRegex.test(email)) {
                alert('Por favor, insira um endereço de e-mail válido.');
                return;
            }

            submitButton.textContent = 'Enviando...';
            submitButton.disabled = true;

            event.target.submit();
        });
    }
});