<template>
  <div class="table-page-layout" :class="{ 'mobile-mode': isMobile }">
    <!-- 顶部操作区（如页头或工具按钮） -->
    <div v-if="$slots.actions" class="layout-section-fixed layout-section-actions">
      <slot name="actions" />
    </div>

    <!-- 查询筛选区（与表格/分页同属统一白色工作面板，柔和分隔线区隔） -->
    <div v-if="$slots.filters" class="layout-section-fixed layout-section-filters">
      <slot name="filters" />
    </div>

    <!-- 滚动区域：表格主体 -->
    <div class="layout-section-scrollable">
      <div class="table-scroll-container">
        <slot name="table" />
      </div>
    </div>

    <!-- 底部分页区 -->
    <div v-if="$slots.pagination" class="layout-section-fixed layout-section-pagination">
      <slot name="pagination" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

const isMobile = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth < 1024
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

<style scoped>
@reference "../../style.css";
/* ==========================================================================
 * Arco GI-DEMO 2838 风格统一查询表格工作面
 * 桌面端：浅灰画布上的单一白色工作卡片，筛选 / 操作 / 表格 / 分页以 1px 柔和线分隔
 * 移动端（<1024px）：恢复自然流式滚动与独立卡片分区，无横向溢出
 * ========================================================================== */
.table-page-layout {
  display: flex;
  flex-direction: column;
  min-width: 0;
  max-height: max(26rem, calc(100dvh - var(--console-header-height, 48px) - 2.5rem));
  border: 1px solid var(--app-border-subtle);
  border-radius: var(--app-radius-xl, 12px);
  background-color: var(--app-surface-card);
  box-shadow: 0 1px 2px rgb(15 23 42 / 4%);
}

.table-page-layout:not(.mobile-mode) > :first-child {
  border-start-start-radius: inherit;
  border-start-end-radius: inherit;
}

.table-page-layout:not(.mobile-mode) > :last-child,
.table-page-layout:not(.mobile-mode) > :last-child > .table-scroll-container {
  border-end-start-radius: inherit;
  border-end-end-radius: inherit;
}

.layout-section-fixed {
  flex-shrink: 0;
  min-width: 0;
}

.layout-section-actions,
.layout-section-filters {
  border-bottom: 1px solid var(--app-border-subtle);
  padding: 14px 20px;
}

/* 兼容内部自带卡片壳的旧筛选区（如 AuditLogView），避免双层边框套盒 */
.layout-section-filters > :deep(.bg-card.border),
.layout-section-filters > :deep(.card) {
  border: 0 !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
  padding: 0 !important;
}

.table-page-layout:not(.mobile-mode) .layout-section-pagination :deep(.arco-pagination-bar) {
  border-radius: 0 0 var(--app-radius-xl, 12px) var(--app-radius-xl, 12px);
}

.layout-section-scrollable {
  flex: auto;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

/* 表格滚动容器：桌面端无缝贴合统一工作面，避免嵌套多余边框 */
.table-scroll-container {
  display: flex;
  flex-direction: column;
  flex: auto;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
}

.table-scroll-container :deep(.table-wrapper) {
  @apply flex-auto overflow-x-auto overflow-y-auto;
  min-height: 0;
  border: 0;
  border-radius: 0;
  scrollbar-gutter: stable;
}

.table-scroll-container :deep(table) {
  @apply w-full;
  min-width: max-content;
  display: table;
}

.table-scroll-container :deep(thead) {
  background-color: var(--app-surface-subtle);
}

.table-scroll-container :deep(th) {
  height: 40px;
  padding: 8px 14px;
  text-align: left;
  font-size: 12px;
  font-weight: 600;
  color: var(--app-text-secondary);
  background-color: var(--app-surface-subtle);
  border-bottom: 1px solid var(--app-border-subtle);
}

.table-scroll-container :deep(td) {
  padding: 10px 14px;
  font-size: 13px;
  color: var(--app-text-primary);
  border-bottom: 1px solid var(--color-border-1, var(--app-border-subtle));
}

/* 统一表格页工具栏按钮与输入框的 Arco 主次层级与紧凑高度 */
.layout-section-filters :deep(.btn),
.layout-section-actions :deep(.btn) {
  height: var(--app-control-height-md, 34px);
  min-height: var(--app-control-height-md, 34px);
  padding: 0 12px;
  border-radius: var(--app-radius-md, 6px);
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  box-shadow: none;
}

.layout-section-filters :deep(.btn-sm),
.layout-section-actions :deep(.btn-sm) {
  height: var(--app-control-height-sm, 28px);
  min-height: var(--app-control-height-sm, 28px);
  padding: 0 10px;
  font-size: 12px;
}

.layout-section-filters :deep(.btn-icon),
.layout-section-actions :deep(.btn-icon) {
  width: var(--app-control-height-md, 34px);
  padding: 0;
}

.table-page-layout :deep(.btn-primary) {
  border-color: rgb(var(--primary-6));
  background-color: rgb(var(--primary-6));
  color: #ffffff;
}

.table-page-layout :deep(.btn-primary:hover:not(:disabled)) {
  border-color: rgb(var(--primary-5));
  background-color: rgb(var(--primary-5));
  color: #ffffff;
}

.table-page-layout :deep(.btn-primary:active:not(:disabled)) {
  border-color: rgb(var(--primary-7));
  background-color: rgb(var(--primary-7));
}

.table-page-layout :deep(.btn-secondary) {
  border-color: var(--app-border-subtle);
  background-color: var(--app-surface-card);
  color: var(--app-text-primary);
}

.table-page-layout :deep(.btn-secondary:hover:not(:disabled)) {
  border-color: var(--app-border-strong);
  background-color: var(--app-surface-subtle);
}

.layout-section-filters :deep(.input),
.layout-section-actions :deep(.input) {
  height: var(--app-control-height-md, 34px);
  min-height: var(--app-control-height-md, 34px);
  border-radius: var(--app-radius-md, 6px);
  border-color: var(--app-border-subtle);
  background-color: var(--app-surface-subtle);
  padding-top: 0;
  padding-bottom: 0;
  font-size: 13px;
  color: var(--app-text-primary);
  box-shadow: none;
}

.layout-section-filters :deep(.input:hover:not(:disabled)),
.layout-section-actions :deep(.input:hover:not(:disabled)) {
  border-color: var(--app-border-strong);
}

.layout-section-filters :deep(.input:focus),
.layout-section-actions :deep(.input:focus) {
  border-color: rgb(var(--primary-6));
  background-color: var(--app-surface-card);
  box-shadow: 0 0 0 2px rgba(var(--primary-6), 0.14);
}

/* 移动端 / 窄屏（<1024px）：自然文档流，无内部裁切，兼容 390px 与移动端卡片 */
.table-page-layout.mobile-mode {
  max-height: none;
  gap: 12px;
  border: 0;
  border-radius: 0;
  background-color: transparent;
  box-shadow: none;
}

.table-page-layout.mobile-mode .layout-section-actions,
.table-page-layout.mobile-mode .layout-section-filters {
  border: 1px solid var(--app-border-subtle);
  border-radius: var(--app-radius-lg, 10px);
  padding: 12px;
  background-color: var(--app-surface-card);
  box-shadow: 0 1px 2px rgb(15 23 42 / 4%);
}

.table-page-layout.mobile-mode .layout-section-scrollable {
  flex: none;
  min-height: fit-content;
}

.table-page-layout.mobile-mode .table-scroll-container {
  height: auto;
  overflow: visible;
  border: 0;
  box-shadow: none;
  background-color: transparent;
}

.table-page-layout.mobile-mode .table-scroll-container :deep(table) {
  flex: none;
  display: table;
  min-width: 100%;
}

.table-page-layout.mobile-mode .layout-section-pagination {
  border: 1px solid var(--app-border-subtle);
  border-radius: var(--app-radius-lg, 10px);
  overflow: hidden;
  box-shadow: 0 1px 2px rgb(15 23 42 / 4%);
}

.table-page-layout.mobile-mode .layout-section-pagination :deep(> div) {
  border-top: 0;
}
</style>
