<script lang="ts" setup>
import * as ElementPlusIconsVue from "@element-plus/icons-vue"
import { computed } from "vue"

/**
 * 1. 本地 SVG 图标名（必须与 SvgIcon 声明一致）
 */
export type IconName = "link"
  | "menu"
  | "access"
  | "bug"
  | "config"
  | "dashboard"
  | "file"
  | "fullscreen-exit"
  | "fullscreen"
  | "keyboard-down"
  | "keyboard-enter"
  | "keyboard-esc"
  | "keyboard-up"
  | "load"
  | "lock"
  | "monitor"
  | "network"
  | "plus"
  | "radar"
  | "search"
  | "setting"

/**
 * 2. Props（v-model 标准）——值可以是本地图标名，或 "el:Xxx" 形式的
 *    Element Plus 内置图标（Xxx 为图标组件的 PascalCase 名称，如 el:Monitor）
 */
const props = defineProps<{
  modelValue: IconName | string | "" // allow empty for clearable
}>()

/**
 * 3. Emits
 */
const emit = defineEmits<{
  (e: "update:modelValue", val: string): void
}>()

const EL_PREFIX = "el:"

/**
 * 4. 图标选项：本地 SVG + Element Plus 内置（全局已注册）
 */
const svgOptions: IconName[] = [
  "dashboard",
  "setting",
  "lock",
  "menu",
  "bug",
  "network",
  "plus",
  "load",
  "config",
  "link",
  "access",
  "file",
  "monitor"
]

const elIconNames = Object.keys(ElementPlusIconsVue).sort()

/**
 * 5. v-model bridge
 */
const iconValue = computed<string>({
  get: () => props.modelValue,
  set: val => emit("update:modelValue", val)
})

/**
 * 6. Safe icon fallback
 */
function isElIcon(name: string) {
  return name.startsWith(EL_PREFIX)
}

function elIconComponent(name: string) {
  return (ElementPlusIconsVue as Record<string, unknown>)[name.slice(EL_PREFIX.length)]
}

function getValidIconName(name: string): IconName {
  return svgOptions.includes(name as IconName)
    ? (name as IconName)
    : "setting"
}
</script>

<template>
  <el-select
    v-model="iconValue"
    clearable
    filterable
    placeholder="请选择图标"
    style="width: 100%"
  >
    <!-- 当前选中图标 -->
    <template #prefix>
      <el-icon v-if="iconValue && isElIcon(iconValue)">
        <component :is="elIconComponent(iconValue)" />
      </el-icon>
      <SvgIcon
        v-else-if="iconValue"
        :name="getValidIconName(iconValue)"
        class="td27-icon"
      />
    </template>

    <!-- 本地 SVG 图标 -->
    <el-option-group label="本地图标">
      <el-option
        v-for="item in svgOptions"
        :key="item"
        :label="item"
        :value="item"
        class="select__option_item"
      >
        <span class="td27-icon">
          <SvgIcon :name="item" />
        </span>
        <span>{{ item }}</span>
      </el-option>
    </el-option-group>

    <!-- Element Plus 内置图标 -->
    <el-option-group label="Element Plus">
      <el-option
        v-for="name in elIconNames"
        :key="`${EL_PREFIX}${name}`"
        :label="`${EL_PREFIX}${name}`"
        :value="`${EL_PREFIX}${name}`"
        class="select__option_item"
      >
        <span class="td27-icon">
          <el-icon>
            <component :is="name" />
          </el-icon>
        </span>
        <span>{{ name }}</span>
      </el-option>
    </el-option-group>
  </el-select>
</template>

<style scoped>
.td27-icon {
  color: rgb(132, 146, 166);
  font-size: 14px;
  margin-right: 10px;
  display: inline-flex;
  align-items: center;
}

.select__option_item {
  display: flex;
  align-items: center;
}
</style>
