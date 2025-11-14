import path from 'path'
import {defineConfig} from 'vite'
import {svelte, vitePreprocess} from '@sveltejs/vite-plugin-svelte'
import pluginPurgeCss from "@mojojoejo/vite-plugin-purgecss";

// https://vitejs.dev/config/
export default defineConfig({
    base: '/',
    plugins: [
        pluginPurgeCss(),
        svelte({
            preprocess: [vitePreprocess()],
            onwarn: (warning, handler) => {
                if (warning.code.startsWith('a11y-')) {
                    return; // silence a11y warnings
                }
                handler(warning);
            },
        }),
    ],
    // build: {
    //     sourcemap: true,
    //     lib: {
    //         entry: 'src/main.ts',
    //         // formats: ['iife'],
    //         name: 'bundle',
    //         // fileName: 'bundle'
    //     }
    // },
    server: {
        host: true,
        port: 5185,
    },
    preview: {
        port: 4185,
    },
    resolve: {
        alias: {
            '@': path.resolve(__dirname, './src'),
        }
    },
})
