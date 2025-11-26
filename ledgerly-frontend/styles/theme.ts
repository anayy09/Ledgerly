import { extendTheme } from '@chakra-ui/react';

const theme = extendTheme({
  colors: {
    brand: {
      50: '#e6f7ff',
      100: '#b3e0ff',
      200: '#80caff',
      300: '#4db3ff',
      400: '#1a9dff',
      500: '#0087e6',
      600: '#006bb3',
      700: '#004f80',
      800: '#00334d',
      900: '#00171a',
    },
  },
  fonts: {
    heading: 'Inter, sans-serif',
    body: 'Inter, sans-serif',
  },
  radii: {
    lg: '8px',
  },
  components: {
    Button: {
      variants: {
        solid: {
          bg: 'brand.500',
          _hover: { bg: 'brand.600' },
        },
      },
    },
  },
});

export default theme;