<script setup>
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  getHomeDecoration,
  saveHomeDecoration,
  publishHomeDecoration,
  uploadImage,
  uploadVideo,
  listUploadFiles,
} from "@/api";

/** 首页 6 个模块，film 固定首位不可移除；顺序即小程序展示顺序 */
const HOME_ORDER = ["film", "philo", "story", "rail", "teaser", "priv"];
const MODULES = {
  film: {
    title: "品牌影片（首屏）",
    desc: "封面 + 视频",
    fixed: true,
  },
  philo: { title: "品牌理念", desc: "单图 · 文案做在图内" },
  story: { title: "品牌故事与数字", desc: "单图 · 文案做在图内" },
  rail: { title: "臻选系列", desc: "指定展示项目与顺序" },
  teaser: { title: "门店区块", desc: "背景图 + 点击热区" },
  priv: { title: "私享会员", desc: "背景图 + 点击热区" },
};

/** 小程序内可跳转的页面，与后端 homePageKeys 对应 */
const PAGE_OPTIONS = [
  { value: "p-home", label: "首页" },
  { value: "p-collection", label: "臻选页 · 全部项目" },
  { value: "p-boutique", label: "门店页 · 门店列表" },
  { value: "p-member", label: "我的页面" },
  { value: "p-appoint", label: "我的预约 · 预约记录" },
  { value: "p-coupon", label: "我的礼券 · 券列表" },
  { value: "p-advisor", label: "专属顾问" },
  { value: "p-story", label: "品牌故事" },
  { value: "p-service", label: "在线客服" },
];

function emptyConfig() {
  return {
    order: [...HOME_ORDER],
    film: { cover: "", video: "", vname: "" },
    philo: { cover: "" },
    story: { cover: "" },
    rail: {
      eb: "The collection",
      title: "臻选系列",
      more: "全部",
      price: true,
      items: [],
    },
    teaser: {
      cover: "",
      link: "p-boutique",
      hot: { x: 12, y: 60, w: 76, h: 30 },
    },
    priv: { cover: "", link: "p-member", hot: { x: 10, y: 62, w: 80, h: 26 } },
  };
}

const config = ref(emptyConfig()); // 正在编辑的草稿
const publishedAt = ref("");
const updatedAt = ref("");
const loading = ref(false);
const saving = ref(false);
const publishing = ref(false);
const activeModules = ref(["film"]);

// 素材库弹窗
const materialVisible = ref(false);
const materials = ref([]);
const materialLoading = ref(false);
const materialTarget = ref(""); // 选中素材要填入的字段路径
const materialKind = ref("image");

const removedKeys = computed(() =>
  HOME_ORDER.filter((k) => !config.value.order.includes(k)),
);

async function load() {
  loading.value = true;
  try {
    const view = await getHomeDecoration("draft");
    config.value = view.config || emptyConfig();
    publishedAt.value = view.published_at || "";
    updatedAt.value = view.updated_at || "";
  } catch {
    // 错误提示由 axios 拦截器统一弹出
  } finally {
    loading.value = false;
  }
}

async function save() {
  saving.value = true;
  try {
    const view = await saveHomeDecoration(config.value);
    publishedAt.value = view.published_at || "";
    updatedAt.value = view.updated_at || "";
    ElMessage.success("草稿已保存");
  } catch {
    // 错误提示由 axios 拦截器统一弹出
  } finally {
    saving.value = false;
  }
}

async function publish() {
  // 发布基于草稿，先保存最新编辑再发布
  publishing.value = true;
  try {
    await saveHomeDecoration(config.value);
    const view = await publishHomeDecoration();
    publishedAt.value = view.published_at || "";
    updatedAt.value = view.updated_at || "";
    ElMessage.success("发布成功，小程序端已更新");
  } catch {
    // 错误提示由 axios 拦截器统一弹出
  } finally {
    publishing.value = false;
  }
}

/** 按点号路径取值，如 film.cover */
function getField(path) {
  return path
    .split(".")
    .reduce((obj, key) => (obj == null ? undefined : obj[key]), config.value);
}

/** 按点号路径赋值 */
function setField(path, value) {
  const keys = path.split(".");
  let obj = config.value;
  for (let i = 0; i < keys.length - 1; i++) {
    if (!obj[keys[i]]) obj[keys[i]] = {};
    obj = obj[keys[i]];
  }
  obj[keys[keys.length - 1]] = value;
}

/** 上传图片/视频并写入对应字段 */
async function handleUpload(opts, fieldPath, kind) {
  const file = opts.file;
  const allowed =
    kind === "video"
      ? ["video/mp4", "video/quicktime", "video/webm"]
      : ["image/jpeg", "image/png", "image/gif", "image/webp"];
  if (!allowed.includes(file.type)) {
    ElMessage.error(
      kind === "video"
        ? "视频仅支持 MP4 / MOV / WEBM"
        : "图片仅支持 JPG / PNG / GIF / WEBP"
    );
    return;
  }
  try {
    const res =
      kind === "video" ? await uploadVideo(file) : await uploadImage(file);
    setField(fieldPath, res.url);
    if (fieldPath === "film.video")
      setField("film.vname", res.name || file.name);
    ElMessage.success("上传成功，记得保存草稿");
  } catch {
    // 错误提示由 axios 拦截器统一弹出
  }
}

function clearField(path) {
  setField(path, "");
}

// 模块排序：仅交换 order 数组里的位置
function moveModule(key, delta) {
  const order = [...config.value.order];
  const from = order.indexOf(key);
  const to = from + delta;
  if (from < 0 || to < 0 || to >= order.length) return;
  [order[from], order[to]] = [order[to], order[from]];
  config.value.order = order;
}

function removeModule(key) {
  if (MODULES[key]?.fixed) return;
  config.value.order = config.value.order.filter((k) => k !== key);
}

function restoreModule(key) {
  if (config.value.order.includes(key)) return;
  // 恢复到默认流程中的位置：找到它后面第一个已存在的模块，插到其前面
  const defaultIndex = HOME_ORDER.indexOf(key);
  let insertAt = config.value.order.length;
  for (let i = defaultIndex + 1; i < HOME_ORDER.length; i++) {
    const at = config.value.order.indexOf(HOME_ORDER[i]);
    if (at >= 0) {
      insertAt = at;
      break;
    }
  }
  const order = [...config.value.order];
  order.splice(insertAt, 0, key);
  config.value.order = order;
}

// 素材库：列出已上传文件，点选后写入当前字段
async function openMaterial(path, kind) {
  materialTarget.value = path;
  materialKind.value = kind;
  materialVisible.value = true;
  materialLoading.value = true;
  try {
    const data = await listUploadFiles();
    materials.value = (data?.items || []).filter((item) => item.kind === kind);
  } catch {
    materials.value = [];
  } finally {
    materialLoading.value = false;
  }
}

function chooseMaterial(url) {
  setField(materialTarget.value, url);
  materialVisible.value = false;
  ElMessage.success("已填入，记得保存草稿");
}

function materialLabel(item) {
  return (item.name || "").replace(/\.[^.]+$/, "").slice(0, 16);
}

function pageLabel(value) {
  return PAGE_OPTIONS.find((p) => p.value === value)?.label || "未设置";
}

onMounted(() => load());
</script>

<template>
  <div class="home-page" v-loading="loading">
    <!-- 顶部操作栏 -->
    <div class="toolbar">
      <div class="toolbar-title">
        <h2>首页装修</h2>
        <span class="sub">6 个模块自由组合 · 支持上下移动与移除</span>
        <div class="status-line">
          <el-tag size="small" type="info"
            >草稿更新：{{ updatedAt || "—" }}</el-tag
          >
          <el-tag size="small" type="success"
            >已发布：{{ publishedAt || "未发布" }}</el-tag
          >
        </div>
      </div>
      <div class="toolbar-actions">
        <el-button :loading="loading" @click="load">重新加载</el-button>
        <el-button type="primary" :loading="saving" @click="save">
          保存草稿
        </el-button>
      </div>
    </div>

    <div class="workbench">
      <!-- 左侧：模块编辑 -->
      <div class="editor">
        <div class="section-note">
          <b>模块化</b
          >：首页由下列模块按顺序拼装，上移/下移调整顺序，移除后小程序不再展示；图片与视频均直接上传，文案建议做在图内。
        </div>

        <el-collapse v-model="activeModules" class="module-list">
          <el-collapse-item
            v-for="(key, index) in config.order"
            :key="key"
            :name="key"
          >
            <template #title>
              <div class="module-title">
                <span class="module-index">{{ index + 1 }}</span>
                <span class="module-name">{{ MODULES[key].title }}</span>
                <span class="module-desc">{{ MODULES[key].desc }}</span>
              </div>
            </template>

            <div class="module-body">
              <!-- 品牌影片 -->
              <template v-if="key === 'film'">
                <div class="field">
                  <label>视频封面</label>
                  <div class="upload-row">
                    <el-image
                      v-if="config.film.cover"
                      :src="config.film.cover"
                      class="thumb"
                      fit="cover"
                    />
                    <div v-else class="thumb-empty">未上传</div>
                    <div class="upload-actions">
                      <el-upload
                        :show-file-list="false"
                        :http-request="
                          (o) => handleUpload(o, 'film.cover', 'image')
                        "
                        accept="image/*"
                      >
                        <el-button size="small">{{
                          config.film.cover ? "重新上传" : "上传图片"
                        }}</el-button>
                      </el-upload>
                      <el-button
                        size="small"
                        link
                        type="primary"
                        @click="openMaterial('film.cover', 'image')"
                        >素材库</el-button
                      >
                      <el-button
                        v-if="config.film.cover"
                        size="small"
                        link
                        type="danger"
                        @click="clearField('film.cover')"
                        >移除</el-button
                      >
                    </div>
                  </div>
                  <div class="hint">视频加载前展示，建议 16:9 · 750×1334</div>
                </div>
                <div class="field">
                  <label>上传视频</label>
                  <div class="upload-row">
                    <video
                      v-if="config.film.video"
                      :src="config.film.video"
                      class="thumb"
                      muted
                      preload="metadata"
                    />
                    <div v-else class="thumb-empty">未上传</div>
                    <div class="upload-actions">
                      <el-upload
                        :show-file-list="false"
                        :http-request="
                          (o) => handleUpload(o, 'film.video', 'video')
                        "
                        accept="video/mp4,video/quicktime,video/webm"
                      >
                        <el-button size="small">{{
                          config.film.video ? "重新上传" : "上传视频"
                        }}</el-button>
                      </el-upload>
                      <el-button
                        v-if="config.film.video"
                        size="small"
                        link
                        type="danger"
                        @click="clearField('film.video')"
                        >移除</el-button
                      >
                    </div>
                  </div>
                  <el-input
                    v-model="config.film.vname"
                    placeholder="视频文件名"
                    class="field-input"
                  />
                  <div class="hint">
                    MP4 / MOV / WEBM，建议 8～15 秒、≤ 100MB
                  </div>
                </div>
              </template>

              <!-- 品牌理念 / 品牌故事 -->
              <template v-else-if="key === 'philo' || key === 'story'">
                <div class="field">
                  <label>{{
                    key === "philo" ? "品牌理念图片" : "品牌故事与数字图片"
                  }}</label>
                  <div class="upload-row">
                    <el-image
                      v-if="config[key].cover"
                      :src="config[key].cover"
                      class="thumb portrait"
                      fit="cover"
                    />
                    <div v-else class="thumb-empty portrait">未上传</div>
                    <div class="upload-actions">
                      <el-upload
                        :show-file-list="false"
                        :http-request="
                          (o) => handleUpload(o, key + '.cover', 'image')
                        "
                        accept="image/*"
                      >
                        <el-button size="small">{{
                          config[key].cover ? "重新上传" : "上传图片"
                        }}</el-button>
                      </el-upload>
                      <el-button
                        size="small"
                        link
                        type="primary"
                        @click="openMaterial(key + '.cover', 'image')"
                        >素材库</el-button
                      >
                      <el-button
                        v-if="config[key].cover"
                        size="small"
                        link
                        type="danger"
                        @click="clearField(key + '.cover')"
                        >移除</el-button
                      >
                    </div>
                  </div>
                  <div class="hint">
                    {{
                      key === "philo"
                        ? "建议 750×1000"
                        : "数字与文案一并做在图内 · 建议 750×1200"
                    }}
                  </div>
                </div>
              </template>

              <!-- 臻选系列 -->
              <template v-else-if="key === 'rail'">
                <div class="field-grid">
                  <div class="field">
                    <label>英文眉标</label
                    ><el-input v-model="config.rail.eb" maxlength="40" />
                  </div>
                  <div class="field">
                    <label>区块标题</label
                    ><el-input v-model="config.rail.title" maxlength="40" />
                  </div>
                  <div class="field">
                    <label>「更多」文案</label
                    ><el-input v-model="config.rail.more" maxlength="40" />
                  </div>
                  <div class="field">
                    <label>显示价格</label
                    ><el-switch
                      v-model="config.rail.price"
                      active-text="显示"
                    />
                  </div>
                </div>
                <div class="field">
                  <label>展示项目</label>
                  <el-select
                    v-model="config.rail.items"
                    multiple
                    filterable
                    allow-create
                    default-first-option
                    placeholder="输入项目 ID 后回车添加"
                    class="field-input"
                  />
                  <div class="hint">
                    已选顺序即小程序横向滑动的展示顺序，建议 4～6 个
                  </div>
                </div>
              </template>

              <!-- 门店 / 私享会员 -->
              <template v-else-if="key === 'teaser' || key === 'priv'">
                <div class="field">
                  <label>背景图</label>
                  <div class="upload-row">
                    <el-image
                      v-if="config[key].cover"
                      :src="config[key].cover"
                      class="thumb wide"
                      fit="cover"
                    />
                    <div v-else class="thumb-empty wide">未上传</div>
                    <div class="upload-actions">
                      <el-upload
                        :show-file-list="false"
                        :http-request="
                          (o) => handleUpload(o, key + '.cover', 'image')
                        "
                        accept="image/*"
                      >
                        <el-button size="small">{{
                          config[key].cover ? "重新上传" : "上传图片"
                        }}</el-button>
                      </el-upload>
                      <el-button
                        size="small"
                        link
                        type="primary"
                        @click="openMaterial(key + '.cover', 'image')"
                        >素材库</el-button
                      >
                      <el-button
                        v-if="config[key].cover"
                        size="small"
                        link
                        type="danger"
                        @click="clearField(key + '.cover')"
                        >移除</el-button
                      >
                    </div>
                  </div>
                  <div class="hint">文案请直接做在图内 · 建议 16:9</div>
                </div>
                <div class="field">
                  <label>点击跳转至</label>
                  <el-select v-model="config[key].link" class="field-input">
                    <el-option
                      v-for="p in PAGE_OPTIONS"
                      :key="p.value"
                      :label="p.label"
                      :value="p.value"
                    />
                  </el-select>
                </div>
                <div class="field">
                  <label>点击热区（单位 %）</label>
                  <div class="hot-inputs">
                    <span
                      >左
                      <el-input-number
                        v-model="config[key].hot.x"
                        :min="0"
                        :max="100"
                        :precision="0"
                        size="small"
                    /></span>
                    <span
                      >上
                      <el-input-number
                        v-model="config[key].hot.y"
                        :min="0"
                        :max="100"
                        :precision="0"
                        size="small"
                    /></span>
                    <span
                      >宽
                      <el-input-number
                        v-model="config[key].hot.w"
                        :min="0"
                        :max="100"
                        :precision="0"
                        size="small"
                    /></span>
                    <span
                      >高
                      <el-input-number
                        v-model="config[key].hot.h"
                        :min="0"
                        :max="100"
                        :precision="0"
                        size="small"
                    /></span>
                  </div>
                </div>
              </template>

              <div class="module-footer">
                <el-button
                  size="small"
                  :disabled="index === 0"
                  @click="moveModule(key, -1)"
                  >上移</el-button
                >
                <el-button
                  size="small"
                  :disabled="index === config.order.length - 1"
                  @click="moveModule(key, 1)"
                  >下移</el-button
                >
                <el-button
                  size="small"
                  type="danger"
                  plain
                  :disabled="MODULES[key].fixed"
                  @click="removeModule(key)"
                  >移除</el-button
                >
              </div>
            </div>
          </el-collapse-item>
        </el-collapse>

        <div v-if="removedKeys.length" class="removed-box">
          <div class="removed-title">已移除模块（内容已保留，可随时恢复）</div>
          <div class="removed-list">
            <span v-for="key in removedKeys" :key="key" class="removed-item">
              {{ MODULES[key].title }}
              <el-button
                size="small"
                link
                type="primary"
                @click="restoreModule(key)"
                >恢复</el-button
              >
            </span>
          </div>
        </div>
      </div>

    </div>

    <!-- 素材库弹窗：列出已上传的图片/视频，替代原型里写死的 6 张图 -->
    <el-dialog
      v-model="materialVisible"
      title="素材库（已上传的文件）"
      width="680px"
    >
      <div v-loading="materialLoading" class="material-grid">
        <div
          v-for="item in materials"
          :key="item.url"
          class="material-item"
          @click="chooseMaterial(item.url)"
        >
          <img v-if="item.kind === 'image'" :src="item.url" :alt="item.name" />
          <video v-else :src="item.url" muted preload="metadata" />
          <span class="material-name">{{ materialLabel(item) }}</span>
        </div>
        <el-empty
          v-if="!materialLoading && !materials.length"
          :description="
            materialKind === 'image'
              ? '还没有上传过图片，请先在字段里上传'
              : '还没有上传过视频'
          "
        />
      </div>
      <template #footer>
        <el-button @click="materialVisible = false">取消</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.home-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  box-sizing: border-box;
  padding: 16px;
  gap: 12px;
}

.toolbar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}
.toolbar-title h2 {
  margin: 0 0 4px;
  font-size: 18px;
}
.toolbar-title .sub {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.status-line {
  display: flex;
  gap: 8px;
  margin-top: 8px;
  flex-wrap: wrap;
}
.toolbar-actions {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.workbench {
  display: flex;
  gap: 16px;
  flex: 1;
  min-height: 0;
}

.editor {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
  padding-right: 8px;
}
.section-note {
  background: var(--el-fill-color-light);
  border-left: 3px solid var(--el-color-primary);
  padding: 10px 12px;
  border-radius: 4px;
  font-size: 12px;
  color: var(--el-text-color-regular);
  line-height: 1.7;
  margin-bottom: 12px;
}
.module-list {
  border-radius: 6px;
}
.module-title {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
}
.module-index {
  width: 20px;
  height: 20px;
  line-height: 20px;
  text-align: center;
  border-radius: 50%;
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-size: 12px;
}
.module-name {
  font-weight: 600;
}
.module-desc {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.module-body {
  padding: 4px 8px 8px;
}

.field {
  margin-bottom: 14px;
}
.field > label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 6px;
}
.field-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 12px;
}
.field-input {
  max-width: 420px;
}
.hint {
  font-size: 11px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
  line-height: 1.5;
}

.upload-row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.thumb {
  width: 120px;
  height: 68px;
  object-fit: cover;
  border-radius: 4px;
  background: var(--el-fill-color);
}
.thumb.portrait {
  height: 120px;
  width: 90px;
}
.thumb.wide {
  width: 160px;
  height: 90px;
}
.thumb-empty {
  width: 120px;
  height: 68px;
  border: 1px dashed var(--el-border-color);
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}
.thumb-empty.portrait {
  width: 90px;
  height: 120px;
}
.thumb-empty.wide {
  width: 160px;
  height: 90px;
}
.upload-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.hot-inputs {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.hot-inputs span {
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 4px;
}
.hot-inputs :deep(.el-input-number) {
  width: 96px;
}

.module-footer {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
  border-top: 1px solid var(--el-border-color-lighter);
  padding-top: 10px;
}

.removed-box {
  margin-top: 12px;
  padding: 12px;
  border: 1px dashed var(--el-border-color);
  border-radius: 6px;
}
.removed-title {
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 8px;
}
.removed-list {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.removed-item {
  background: var(--el-fill-color-light);
  border-radius: 14px;
  padding: 2px 10px;
  font-size: 12px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.material-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
  min-height: 160px;
}
.material-item {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  overflow: hidden;
  cursor: pointer;
  text-align: center;
  transition: border-color 0.2s;
}
.material-item:hover {
  border-color: var(--el-color-primary);
}
.material-item img,
.material-item video {
  width: 100%;
  height: 90px;
  object-fit: cover;
  display: block;
}
.material-name {
  display: block;
  font-size: 11px;
  padding: 4px;
  color: var(--el-text-color-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 1100px) {
  .workbench {
    flex-direction: column;
  }
}
</style>
