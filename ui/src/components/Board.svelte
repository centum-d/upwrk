<script lang="ts">
    import Feeds from "@/components/feed/Feeds.svelte";
    import DashLayout from "@/components/layouts/DashLayout.svelte";
    import {onMount} from "svelte";
    import axios from "axios";
    import {replace} from "svelte-spa-router";
    import {user} from "@/stores/user";
    import {auth} from "@/stores/auth";

    onMount(async () => {
        try {
            const response = await axios.get('/users/me')

            if (response.status === 200) {
                user.set(response.data)
            }
        } catch (e) {
            if (e.response.status === 401 || e.response.status === 404) {
                user.set(null)
                auth.set(null)

                await replace('/login')
            }
        }
    })
</script>

<DashLayout>
    <Feeds/>
</DashLayout>