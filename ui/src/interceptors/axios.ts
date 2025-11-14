import axios from "axios";
import {auth} from "@/stores/auth";
import {user} from "@/stores/user";
import {push} from "svelte-spa-router";

axios.defaults.baseURL = import.meta.env.VITE_API_URL;
axios.defaults.headers.post['Content-Type'] = 'application/json'

axios.interceptors.request.use(
    config => {
        const localStorageAuth = localStorage.getItem('auth')

        if (auth) {
            try {
                let parsedAuth = JSON.parse(localStorageAuth)

                if (parsedAuth.access_token) {
                    //@ts-ignore
                    config.headers['Authorization'] = `Bearer ${parsedAuth.access_token}`;
                }
            } catch (e) {
                auth.set(null)
                user.set(null)

                push('/login').then(r => r)
            }
        }

        return config;
    },
    error => {
        return Promise.reject(error);
    }
);

// let refresh = false;
//
// axios.interceptors.response.use(resp => resp, async error => {
//     if (error.response.status === 401) {
//         auth.set(null)
//         user.set(null)
//         await push('/login');
//     }
//
//     return error;
// });

// let refresh = false;
//
// axios.interceptors.response.use(resp => resp, async error => {
//     if (error.response.status === 401 && !refresh) {
//         refresh = true;
//
//         const response = await axios.post('refresh', {}, {withCredentials: true});
//
//         if (response.status === 200) {
//             axios.defaults.headers.common['Authorization'] = `Bearer ${response.data.token}`;
//
//             return axios(error.config);
//         }
//     }
//
//     refresh = false;
//     return error;
// });