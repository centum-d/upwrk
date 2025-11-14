import { writable } from 'svelte/store'

const stored = localStorage.theme || "light"

export const theme = writable(stored || "light")

theme.subscribe((value) => {
    document.body.setAttribute("data-bs-theme", value);

    localStorage.theme = value
})