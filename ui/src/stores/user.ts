// src/stores/user.ts
import { writable } from 'svelte/store'

interface User {
    created_at: number
    updated_at: number
    id: string
    password: string
    username: string
}

export const user = writable<User>(JSON.parse(localStorage.getItem('user')))

user.subscribe((value) => localStorage.user = JSON.stringify(value))