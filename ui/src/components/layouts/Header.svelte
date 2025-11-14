<script lang="ts">
    import {theme} from "@/stores/theme";
    import {auth} from "@/stores/auth";
    import {user} from "@/stores/user";
    import IconMoon from "@tabler/icons-svelte/dist/svelte/icons/IconMoon.svelte";
    import IconSun from "@tabler/icons-svelte/dist/svelte/icons/IconSun.svelte";
    import IconLogout from "@tabler/icons-svelte/dist/svelte/icons/IconLogout.svelte";
    import {link, push} from "svelte-spa-router";

    $: logout = async () => {
        user.set(null)
        auth.set(null)

        await push('/login');
    }
</script>

<header class="navbar navbar-expand-md navbar-light d-print-none">
    <div class="container-xl">
        <h1 class="navbar-brand navbar-brand-autodark d-none-navbar-horizontal pe-0 pe-md-3">
            <a href="/" use:link>
                <img src="/static/logo.svg" width="110" height="32" alt="Upwrk" class="navbar-brand-image">
            </a>
        </h1>
        <div class="navbar-nav flex-row order-md-last">
            <div class="d-flex">
                <a href='/#/' on:click|preventDefault={() => theme.set('dark')} class="nav-link px-0 hide-theme-dark" data-bs-toggle="tooltip" data-bs-placement="bottom" aria-label="Enable dark mode" data-bs-original-title="Enable dark mode">
                    <IconSun stroke="1.5" size="20" class="text-yellow" />
                </a>
                <a href="/#/" on:click|preventDefault={() => theme.set('light')} class="nav-link px-0 hide-theme-light" data-bs-toggle="tooltip" data-bs-placement="bottom" aria-label="Enable light mode" data-bs-original-title="Enable light mode">
                    <IconMoon stroke="1.5" size="20" />
                </a>
                <a href="/#/" on:click|preventDefault={logout}  class="nav-link px-0">
                    <IconLogout stroke="1.5" size="20" />
                </a>
            </div>
        </div>
    </div>
</header>