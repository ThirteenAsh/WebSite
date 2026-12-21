<template>
  <button class="letter-trigger" aria-haspopup="dialog" type="button">
    <span>打开简介</span>
    <svg aria-hidden="true" width="26" height="26" viewBox="0 0 32 32">
      <g transform="rotate(-13 16 16)" stroke-linejoin="round">
        <rect
          x="3"
          y="9"
          width="24"
          height="17"
          rx="3"
          fill="#62d9ef"
          stroke="#4164bc"
          stroke-width="1.8"
        />
        <path d="M4 23L15 15L26 24" fill="#ffa3ae" />
        <path
          d="M4 10L15 20L26 10Z"
          fill="#fff4cf"
          stroke="#4164bc"
          stroke-width="1.8"
        />
      </g>
      <path
        d="M24 1L26 7L32 9L26 11L24 17L22 11L16 9L22 7Z"
        fill="#ffce41"
        stroke="#f38444"
      />
    </svg>
  </button>
</template>

<style scoped>
.letter-trigger {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  background: none;
  border: 0;
  padding: 5px 0;
  translate: 0 1px;
  font-size: 14px;
  line-height: 1;
  font-weight: 800;
  white-space: nowrap;
}
.letter-trigger span {
  background: linear-gradient(
    100deg,
    #e44e32,
    #d54881 16%,
    #8754d3 30%,
    #2467ca 42%,
    #00877d 56%,
    #e44e32,
    #d54881,
    #8754d3
  );
  background-size: 175% 100%;
  background-clip: text;
  color: transparent;
  transition: background-position 0.36s ease-out;
}
.letter-trigger:is(:hover, :focus-visible) span {
  background-position: 100% 50%;
}
[data-theme="dark"] .letter-trigger span {
  filter: brightness(1.65);
}
.letter-trigger svg {
  transition: transform 0.25s;
}
.letter-trigger:is(:hover, :focus-visible) svg {
  transform: translateY(-3px) rotate(12deg);
}
</style>
