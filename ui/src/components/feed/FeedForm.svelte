<script lang="ts">
    import axios from "axios";
    import {createForm} from 'felte'
    import * as yup from "yup";
    import {validator} from "@felte/validator-yup";
    import {createEventDispatcher, onMount} from "svelte";

    const dispatch = createEventDispatcher();

    export let feed = null

    let initialValues = {
        name: '',
        path: '',
    }

    const schema = yup.object({
        name: yup.string().required(),
        path: yup.string().required(),
    });

    const {form, data, reset, errors, setFields} = createForm({
        extend: validator({schema}),
        onSubmit: async (values) => {
            try {
                if (feed) {
                    const response = await axios.put('/feeds/' + feed.id, values);

                    if (response.status === 200) {
                        dispatch('feedUpdated', response.data)
                    }
                } else {
                    const response = await axios.post('/feeds', values);

                    if (response.status === 200) {
                        dispatch('feedCreated', response.data)

                        await setInitValues()
                    }
                }
            } catch (e) {
                console.log(e.response)
            }
        },
    });

    async function setInitValues() {
        reset()

        setFields(initialValues)
    }

    onMount(async () => {
        if (feed) {
            initialValues = {
                name: feed.name,
                path: feed.path,
            }
        }

        await setInitValues()
    })
</script>

<form use:form on:submit|preventDefault autocomplete="off">
    <div class="row mb-3">
        <div class="col">
            <label class="form-label" for="name">Name</label>
            <input type="text" name="name" id="name" class="form-control" class:is-invalid={$errors.name}/>
            {#if $errors.name}
                <span class="invalid-feedback">{$errors.name}</span>
            {/if}
        </div>
    </div>

    <div class="row mb-3">
        <div class="col">
            <label class="form-label" for="path">Path</label>
            <input type="text" name="path" id="path" class="form-control" class:is-invalid={$errors.path}/>
            {#if $errors.path}
                <span class="invalid-feedback">{$errors.path}</span>
            {/if}
        </div>
    </div>

    <div class="row">
        <div class="col d-flex justify-content-end">
            <button type="submit" class="btn btn-primary">
                {#if feed}
                    Save
                {:else }
                    Add Feed
                {/if}
            </button>
        </div>
    </div>
</form>