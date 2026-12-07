import { mount } from 'svelte';
import App from './App.svelte';
import { readTheme, themeKey } from './lib/theme';
import './app.css';
import './lobby.css';
import './games.css';

const target = document.getElementById('app');
if (!target) throw new Error('Ryevo application root is missing.');

const initialTheme = readTheme(() => localStorage.getItem(themeKey));
document.documentElement.dataset.theme = initialTheme;
mount(App, { target, props: { initialTheme } });
