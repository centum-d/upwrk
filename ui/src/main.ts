// import './assets/css/tabler.min.css'
import '@tabler/core/dist/js/tabler'
import '@tabler/core/dist/css/tabler.css'
import './interceptors/axios';

import App from './App.svelte'

const app = new App({
  target: document.getElementById('app'),
})

export default app
