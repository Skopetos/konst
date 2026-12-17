// Κινήσεις: Lenis (smooth scroll), GSAP + ScrollTrigger (reveal, counters, τέντα).
// Σέβεται το prefers-reduced-motion: αν είναι ενεργό, δεν τρέχει τίποτα από αυτά.
import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import Lenis from 'lenis';

gsap.registerPlugin(ScrollTrigger);

const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const finePointer = window.matchMedia('(pointer: fine)').matches;

function initSmoothScroll() {
  // Στα κινητά αφήνουμε το εγγενές scroll (πιο ομαλό και φθηνό σε μέτριες συσκευές).
  if (!finePointer) return null;
  const lenis = new Lenis({ duration: 1.1, smoothWheel: true });
  lenis.on('scroll', ScrollTrigger.update);
  gsap.ticker.add((time) => lenis.raf(time * 1000));
  gsap.ticker.lagSmoothing(0);
  return lenis;
}

function initReveal() {
  gsap.utils.toArray<HTMLElement>('.reveal').forEach((el) => {
    gsap.fromTo(
      el,
      { opacity: 0, y: 24 },
      {
        opacity: 1,
        y: 0,
        duration: 0.8,
        ease: 'power2.out',
        scrollTrigger: { trigger: el, start: 'top 88%', once: true },
      },
    );
  });
}

function initHero() {
  // Η είσοδος του κειμένου γίνεται με CSS (βλ. global.css), ώστε να φαίνεται ακόμα κι αν η JS καθυστερήσει.
  // Εδώ μόνο χωρίζουμε τον τίτλο σε λέξεις-μάσκες.
  maskWords(document.querySelector<HTMLElement>('.hero-title'));

  gsap.to('.scroll-dot', { y: 14, repeat: -1, yoyo: true, duration: 0.8, ease: 'power1.inOut' });

}

// Τυλίγει κάθε λέξη σε «μάσκα» (κρυφή λωρίδα) ώστε να μπορεί να ανέβει μέσα της.
// Επιστρέφει τα εσωτερικά στοιχεία των λέξεων για να τα animate-άρουμε.
function maskWords(el: HTMLElement | null): HTMLElement[] {
  if (!el) return [];
  const inners: HTMLElement[] = [];
  const walk = (node: ChildNode) => {
    if (node.nodeType === Node.TEXT_NODE) {
      const frag = document.createDocumentFragment();
      (node.textContent ?? '').split(/(\s+)/).forEach((part) => {
        if (!part) return;
        if (/^\s+$/.test(part)) {
          frag.append(part);
          return;
        }
        const mask = document.createElement('span');
        mask.className = 'split-mask';
        const inner = document.createElement('span');
        inner.className = 'split-inner';
        inner.style.setProperty('--i', String(inners.length));
        inner.textContent = part;
        mask.append(inner);
        frag.append(mask);
        inners.push(inner);
      });
      node.replaceWith(frag);
    } else if (node instanceof HTMLElement) {
      Array.from(node.childNodes).forEach(walk);
    }
  };
  Array.from(el.childNodes).forEach(walk);
  return inners;
}

// Parallax: το φόντο κινείται πιο αργά από το περιεχόμενο (scrub = δεμένο με το scroll).
function initParallax() {
  gsap.utils.toArray<HTMLElement>('[data-parallax]').forEach((el) => {
    gsap.fromTo(
      el,
      { yPercent: -8 },
      {
        yPercent: 8,
        ease: 'none',
        scrollTrigger: { trigger: el.parentElement, start: 'top bottom', end: 'bottom top', scrub: true },
      },
    );
  });
}

function initCounters() {
  gsap.utils.toArray<HTMLElement>('.counter').forEach((el) => {
    const target = Number(el.dataset.to ?? 0);
    const obj = { v: 0 };
    gsap.to(obj, {
      v: target,
      duration: 1.8,
      ease: 'power2.out',
      scrollTrigger: { trigger: el, start: 'top 90%', once: true },
      onUpdate: () => {
        el.textContent = Math.round(obj.v).toLocaleString('el-GR');
      },
    });
  });
}

if (!reduce) {
  initSmoothScroll();
  initHero();
  initReveal();
  initParallax();
  initCounters();
} else {
  // Χωρίς κίνηση: όλα ορατά, χωρίς animations.
  document.querySelectorAll<HTMLElement>('.reveal').forEach((el) => {
    el.style.opacity = '1';
    el.style.transform = 'none';
  });
  document.querySelectorAll<HTMLElement>('.counter').forEach((el) => {
    el.textContent = Number(el.dataset.to ?? 0).toLocaleString('el-GR');
  });
}
