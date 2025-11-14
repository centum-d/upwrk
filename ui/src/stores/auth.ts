// src/stores/user.ts
import { writable } from 'svelte/store'

interface Auth {
    access_token: string
    refresh_token: string
}

export const auth = writable<Auth>(JSON.parse(localStorage.getItem('auth')))

auth.subscribe((value) => localStorage.auth = JSON.stringify(value))