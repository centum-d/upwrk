<script lang="ts">
    import {link} from "svelte-spa-router";

    export let items = []
</script>

{#if items.length}
    <div class="container-xl">
        <div class="row g-2 mb-3">
            <div class="col">
                <ol class="breadcrumb breadcrumb-arrows">
                    {#each items as item, index}
                        {#if index === items.length - 1}
                            <li class="breadcrumb-item active"><a href="/#/">{item.name}</a></li>
                        {:else}
                            <li class="breadcrumb-item"><a href="{item.url}" use:link>{item.name}</a></li>
                        {/if}
                    {/each}
                </ol>
            </div>
        </div>
    </div>
{/if}