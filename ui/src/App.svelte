<script lang="ts">
    import routes from "@/routes";
    import Router from 'svelte-spa-router'

    // Handles the "conditionsFailed" event dispatched by the router when a component can't be loaded because one of its pre-condition failed
    function conditionsFailed(event) {
        console.error('conditionsFailed event', event.detail)
    }

    // Handles the "routeLoaded" event dispatched by the router when a component was loaded
    function routeLoaded(event) {
        console.log('routeLoaded event', event.detail)
    }
</script>

<svelte:head>
    <style>
        @import url('https://rsms.me/inter/inter.css');
        :root {
            --tblr-font-sans-serif: 'Inter Var', -apple-system, BlinkMacSystemFont, San Francisco, Segoe UI, Roboto, Helvetica Neue, sans-serif;
        }
        body {
            font-feature-settings: "cv03", "cv04", "cv11";
        }
    </style>
</svelte:head>

<Router {routes} on:routeLoaded={routeLoaded} on:conditionsFailed={conditionsFailed} />