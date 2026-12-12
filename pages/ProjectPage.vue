<template>
<AppLayout :pageTitle="Title + ' | projects | cptx'" :description="Summary" :canonicalURL="'https://cptx.ee' + Href" :lang="'en'" :ogType="'article'">
  <div class="list-container addons">
    <p class="addons-crumb"><a href="/projects/">projects</a> / <a :href="kindHref">{{ kind }}</a> / {{ Title }}</p>
    <h1 class="addons-title">{{ Title }}</h1>
    <p class="pj-summary">{{ Summary }}</p>
    <dl class="pj-facts">
      <div><dt>status</dt><dd><span :class="'pj-status pj-' + Status">{{ StatusLabel }}</span></dd></div>
      <div><dt>kind</dt><dd><a :href="kindHref">{{ kind }}</a></dd></div>
      <div v-if="hasLink"><dt>link</dt><dd><a :href="link">{{ linkLabel }} ↗</a></dd></div>
      <div><dt>hardware</dt><dd><span v-for="k in hardware" class="pj-part">{{ k }}</span></dd></div>
      <div><dt>software</dt><dd><span v-for="k in software" class="pj-part">{{ k }}</span></dd></div>
    </dl>
    <div class="wb-body pj-body" v-html="body"></div>
    <p class="hm-stats wb-back"><a href="/projects/">← all projects</a></p>
  </div>
</AppLayout>
</template>
