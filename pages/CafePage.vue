<template>
<AppLayout :pageTitle="'café con c | cptx'" :description="'My favourite cafés, judged on four letters with the Gio scale: calidad, precio, temática, xclusividad.'" :canonicalURL="'https://cptx.ee/projects/cafe-con-c/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <p class="addons-crumb"><a href="/projects/">projects</a> / café con c</p>
    <h1 class="addons-title">café con c</h1>
    <p class="hm-stats">{{ count }} cafés · {{ cityCount }} cities · 2021–2022, back in 2026</p>

    <p class="cc-intro">[Draft for Carlos to rewrite] Café con C keeps the coffees I've had and what I made of them. Every place gets four letters, each judged on the Gio scale, a fair way to rate anything that a friend of mine uses; the cptx mark is their average. The project paused in 2022 and is now back.</p>

    <div class="cc-scale">
      <dl class="cc-letters">
        <div><dt>C</dt><dd>calidad · the coffee</dd></div>
        <div><dt>P</dt><dd>precio · what you pay for what you get</dd></div>
        <div><dt>T</dt><dd>temática · the vibe, the decoration</dd></div>
        <div><dt>X</dt><dd>xclusividad · how special they make you feel</dd></div>
      </dl>
      <dl class="cc-gio"><div><dt><i class="bean"></i><i class="bean"></i><i class="bean"></i><i class="bean"></i></dt><dd>I like it, and can't see how anyone wouldn't</dd></div><div><dt><i class="bean"></i><i class="bean"></i><i class="bean"></i><i class="bean off"></i></dt><dd>I like it, and can see why someone wouldn't</dd></div><div><dt><i class="bean"></i><i class="bean"></i><i class="bean off"></i><i class="bean off"></i></dt><dd>not for me, but I can see why someone would</dd></div><div><dt><i class="bean"></i><i class="bean off"></i><i class="bean off"></i><i class="bean off"></i></dt><dd>not for me, and I can't see who it's for</dd></div></dl>
    </div>

    <p v-if="hasCafes" class="hm-filters cc-sort"><span class="hm-filter-label">rank</span><a v-for="s in sorts" :href="s.Href" :class="{ 'hm-opt': true, 'hm-active': s.Active }" rel="nofollow">{{ s.Label }}</a></p>

    <div v-if="hasCafes" class="cc-list">
      <details v-for="c in cafes" class="cc-card" :id="c.Slug">
        <summary>
          <span class="cc-top"><span class="cc-rank">{{ c.Rank }}</span><span>{{ c.Date }}</span></span>
          <span class="cc-name">{{ c.Name }}</span>
          <span v-if="c.HasWhere" class="cc-where">{{ c.Where }}</span>
          <span class="cc-mark">CPTX <b>{{ c.CPTX }}</b></span>
          <span class="cc-ls"><span v-for="s in c.Scores" class="cc-l" :title="s.Label" :aria-label="s.Label"><b>{{ s.Letter }}</b><i v-for="b in s.Beans" :class="b.Class"></i></span></span>
          <span v-if="c.HasBody" class="cc-open">read</span>
        </summary>
        <div v-if="c.HasBody" class="cc-body" lang="es" v-html="c.Body"></div>
        <p class="cc-facts"><a :href="c.Map" rel="noopener">map ↗</a><span v-if="c.HasPrice"> · {{ c.Price }}</span><span v-if="c.HasInfo"> · {{ c.Info }}</span></p>
      </details>
    </div>
    <p v-else class="hm-legend">No cafés yet.</p>

    <section class="cc-next">
      <h2 class="lk-head">coming up</h2>
      <p class="cc-next-list"><span v-for="n in next">{{ n }}</span></p>
    </section>
  </div>
</AppLayout>
</template>
