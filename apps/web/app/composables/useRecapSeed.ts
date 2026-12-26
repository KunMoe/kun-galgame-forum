export const useRecapSeed = () =>
  useState('annual-recap-seed', () => Math.floor(Math.random() * 0x7fffffff))
