import { useEffect, useState } from 'react';

export function useTypewriter(words, speed = 70, pause = 1200) {
  const [wordIndex, setWordIndex] = useState(0);
  const [charIndex, setCharIndex] = useState(0);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    const currentWord = words[wordIndex];
    const doneTyping = !deleting && charIndex === currentWord.length;
    const doneDeleting = deleting && charIndex === 0;

    const timeout = window.setTimeout(
      () => {
        if (doneTyping) {
          setDeleting(true);
          return;
        }

        if (doneDeleting) {
          setDeleting(false);
          setWordIndex((index) => (index + 1) % words.length);
          return;
        }

        setCharIndex((index) => index + (deleting ? -1 : 1));
      },
      doneTyping ? pause : deleting ? speed / 2 : speed
    );

    return () => window.clearTimeout(timeout);
  }, [charIndex, deleting, pause, speed, wordIndex, words]);

  return words[wordIndex].slice(0, charIndex);
}
