<script lang="ts">
    import Header from "./Header.svelte";
    import Footer from "./Footer.svelte";
    import Alert from "@/components/Alert.svelte";
    import {onMount} from "svelte";
    import axios from "axios";
    import {user} from "@/stores/user";
    import {auth} from "@/stores/auth";
    import {push} from "svelte-spa-router";

    onMount(async () => {
        document.body.classList.remove('d-flex', 'flex-column');
        document.body.classList.add('layout-boxed');

        // try {
        //     const response = await axios.get('/users/me')
        //
        //     if (response.status === 200) {
        //         user.set(response.data)
        //     }
        // } catch (e) {
        //     if (e.response.status === 401) {
        //         auth.set(null)
        //         user.set(null)
        //
        //         await push('/login')
        //     }
        // }
    })
</script>

<Header/>

<slot/>

<Alert/>

<Footer/>