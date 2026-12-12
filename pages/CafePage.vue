<template>
<AppLayout :pageTitle="'café con c | cptx'" :description="'My favourite cafés, judged on four letters with the Gio scale: calidad, precio, temática, xclusividad.'" :canonicalURL="'https://cptx.ee/projects/cafe-con-c/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <p class="addons-crumb"><a href="/projects/">projects</a> / café con c</p>
    <h1 class="addons-title">café con c</h1>
    <p class="hm-stats">{{ count }} cafés · {{ cityCount }} cities · 2021–2022</p>

    <div class="cc-scale">
      <dl class="cc-letters">
        <div><dt>C</dt><dd>calidad · the coffee</dd></div>
        <div><dt>P</dt><dd>precio · what you pay for what you get</dd></div>
        <div><dt>T</dt><dd>temática · the vibe, the decoration</dd></div>
        <div><dt>X</dt><dd>xclusividad · how special they make you feel</dd></div>
      </dl>
      <dl class="cc-gio">
        <div><dt>●●●●</dt><dd>I like it, and can't see how anyone wouldn't</dd></div>
        <div><dt>●●●○</dt><dd>I like it, and can see why someone wouldn't</dd></div>
        <div><dt>●●○○</dt><dd>not for me, but I can see why someone would</dd></div>
        <div><dt>●○○○</dt><dd>not for me, and I can't see who it's for</dd></div>
      </dl>
    </div>

    <p v-if="hasCafes" class="hm-filters cc-sort"><span class="hm-filter-label">sort</span><a v-for="s in sorts" :href="s.Href" :class="{ 'hm-opt': true, 'hm-active': s.Active }" rel="nofollow">{{ s.Label }}</a></p>

    <div v-if="hasCafes" class="cc-list">
      <article v-for="c in cafes" class="cc-card" :id="c.Slug">
        <p class="cc-top"><span>No. {{ c.Number }}</span><span>{{ c.Date }}</span></p>
        <h2 class="cc-name">{{ c.Name }}</h2>
        <p v-if="c.HasWhere" class="cc-where">{{ c.Where }} · <a :href="c.Map" rel="noopener">map ↗</a></p>
        <p class="cc-scores"><span v-for="s in c.Scores" class="cc-score" :title="s.Label" :aria-label="s.Label"><b>{{ s.Letter }}</b> {{ s.Dots }}</span></p>
        <p class="cc-cptx">cptx {{ c.CPTX }} / 4</p>
        <div v-if="c.HasBody" class="cc-body" lang="es" v-html="c.Body"></div>
        <p v-if="c.HasPrice" class="cc-facts">{{ c.Price }}<span v-if="c.HasInfo"> · {{ c.Info }}</span></p>
      </article>
    </div>
    <p v-else class="hm-legend">No cafés yet.</p>
  </div>
</AppLayout>
</template>
