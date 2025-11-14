<script lang="ts">
    import axios from "axios";
    import * as yup from "yup";
    import {createForm} from 'felte'
    import {validator} from "@felte/validator-yup";
    import {createEventDispatcher, onMount} from "svelte";
    import {notifications} from "@/stores/notifications.js";

    const dispatch = createEventDispatcher();

    export let feed
    export let filter = null

    let loading = false

    let initialValues = {
        name: '',
        and_terms: '',
        or_terms: '',
        exclude_terms: '',
    }

    const schema = yup.object({
        name: yup.string().trim().required(),
        and_terms: yup.string().trim(),
        or_terms: yup.string().trim(),
        exclude_terms: yup.string().trim(),
    });

    const {form, data, reset, errors, setFields} = createForm({
        extend: validator({schema}),
        onSubmit: async (values) => {
            try {
                loading = true

                if (filter) {
                    const response = await axios.put('/feeds/' + feed.id + '/filters/' + filter.id, values);

                    if (response.status === 200) {
                        notifications.success('Filter updated')

                        dispatch('filterUpdated', response.data)

                        loading = false
                    }
                } else {
                    const response = await axios.post('/feeds/' + feed.id + '/filters', values);

                    if (response.status === 200) {
                        notifications.success('Filter created')

                        dispatch('filterCreated', response.data)

                        loading = false

                        await setInitValues()
                    }
                }

                let modal = bootstrap.Modal.getInstance(document.getElementById('modal-update-filter'))
                modal.hide();
            } catch (e) {
                loading = false
                console.log(e.response)
            }
        },
    });

    async function setInitValues() {
        reset()

        setFields(initialValues)
    }

    onMount(async () => {
        if (filter) {
            initialValues = {
                name: filter.name,
                and_terms: filter.and_terms,
                or_terms: filter.or_terms,
                exclude_terms: filter.exclude_terms,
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
            <label class="form-label" for="and_terms">All of these words</label>
            <textarea name="and_terms" id="and_terms" rows="3" class="form-control" class:is-invalid={$errors.and_terms}/>
            {#if $errors.and_terms}
                <span class="invalid-feedback">{$errors.and_terms}</span>
            {/if}
        </div>
    </div>

    <div class="row mb-3">
        <div class="col">
            <label class="form-label" for="or_terms">Any of these words</label>
            <textarea name="or_terms" id="or_terms" rows="3" class="form-control" class:is-invalid={$errors.or_terms}/>
            {#if $errors.or_terms}
                <span class="invalid-feedback">{$errors.or_terms}</span>
            {/if}
        </div>
    </div>

    <div class="row mb-3">
        <div class="col">
            <label class="form-label" for="exclude_terms">Exclude these words</label>
            <textarea name="exclude_terms" id="exclude_terms" rows="6" class="form-control" class:is-invalid={$errors.exclude_terms}/>
            {#if $errors.exclude_terms}
                <span class="invalid-feedback">{$errors.exclude_terms}</span>
            {/if}
        </div>
    </div>

    <div class="row">
        <div class="col d-flex justify-content-end">
            <button type="submit" class="btn btn-primary w-100" class:btn-loading={loading}>
                {#if filter}
                    Save
                {:else }
                    Create
                {/if}
            </button>
        </div>
    </div>
</form>