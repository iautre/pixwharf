<template>
    <a-card hoverable :style="{ marginTop: '10px', width: '600px' }">
        <a-space>
            <template #split>
                <a-divider direction="vertical" />
            </template>
            <a-image :src="fileInfo.url" width="180"></a-image>
            <a-tabs default-active-key="1">
                <a-tab-pane key="1" title="原始">
                    <a-typography>
                        url:
                        <a-typography-paragraph copyable>
                            {{ form.url }}
                        </a-typography-paragraph>
                        markdown:
                        <a-typography-paragraph copyable>
                            {{ form.markdown }}
                        </a-typography-paragraph>
                        html:
                        <a-typography-paragraph copyable>
                            {{ form.html }}
                        </a-typography-paragraph>

                    </a-typography>
                </a-tab-pane>
            </a-tabs>
        </a-space>
    </a-card>
</template>
<script lang="ts" setup>
import { ref, computed } from 'vue'
const props = defineProps<{ fileInfo: any }>()
const fileType = ref("large")
const form = computed(() => {
    if (fileType.value == "mini") {
        return {
            url: props.fileInfo.url,
            markdown: `![${props.fileInfo.name}](${props.fileInfo.url} "${props.fileInfo.name}")`,
            html: `<img decoding="async" src="${props.fileInfo.url}" alt="${props.fileInfo.name}" >`
        }
    } else if (fileType.value == "small") {
        return {
            url: props.fileInfo.url,
            markdown: `![${props.fileInfo.name}](${props.fileInfo.url} "${props.fileInfo.name}")`,
            html: `<img decoding="async" src="${props.fileInfo.url}" alt="${props.fileInfo.name}" >`
        }
    } else if (fileType.value == "medium") {
        return {
            url: props.fileInfo.url,
            markdown: `![${props.fileInfo.name}](${props.fileInfo.url} "${props.fileInfo.name}")`,
            html: `<img decoding="async" src="${props.fileInfo.url}" alt="${props.fileInfo.name}" >`
        }
    } else {
        return {
            url: props.fileInfo.url,
            markdown: `![${props.fileInfo.name}](${props.fileInfo.url} "${props.fileInfo.name}")`,
            html: `<img decoding="async" src="${props.fileInfo.url}" alt="${props.fileInfo.name}" >`
        }
    }

})

</script>
<style scoped></style>