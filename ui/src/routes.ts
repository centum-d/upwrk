import {push, replace} from "svelte-spa-router";
import axios from "axios";
import {wrap} from "svelte-spa-router/wrap";
import NotFound from '@/components/NotFound.svelte'
import {auth} from "@/stores/auth";
import {user} from "@/stores/user";

const authGuard = async () => {
    try {
        const response = await axios.get('/users/me')

        if (response.status === 200) {
            user.set(response.data)
            return true
        }
    } catch (e) {
        if (e.response.status === 401) {
            auth.set(null)
            user.set(null)

            await push('/login')
        }
    }

    return false
}

const routes = {
    "/": wrap({
        asyncComponent: () => import("@/components/Board.svelte"),
    }),

    "/login": wrap({
        asyncComponent: () => import("@/components/auth/Login.svelte"),
    }),

    "/registration": wrap({
        asyncComponent: () => import("@/components/auth/Register.svelte"),
    }),

    "/feeds/:fdid": wrap({
        asyncComponent: () => import("@/components/feed/Feed.svelte"),
        conditions: [authGuard]
    }),

    "/feeds/:fdid/filters/:frid": wrap({
        asyncComponent: () => import("@/components/filter/Filter.svelte"),
        conditions: [authGuard]
    }),

    // Using named parameters, with last being optional
    // '/author/:first/:last?': Author,

    // Wildcard parameter
    // '/book/*': Book,

    // Catch-all
    // This is optional, but if present it must be the last
    '*': NotFound,
}

export default routes;