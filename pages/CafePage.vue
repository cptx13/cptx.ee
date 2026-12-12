<template>
<AppLayout :pageTitle="'café con c | cptx'" :description="'My favourite cafés, judged on four letters with the Gio scale: calidad, precio, temática, xclusividad.'" :canonicalURL="'https://cptx.ee/projects/cafe-con-c/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <p class="addons-crumb"><a href="/projects/">projects</a> / café con c</p>
    <h1 class="addons-title">café con c</h1>
    <p class="hm-stats">{{ count }} cafés · {{ cityCount }} cities · 2021–2022</p>


    <section class="cc-how" aria-label="How the cafés are scored">
      <ul class="cc-letters">
        <li><b>C</b><span>calidad</span><small>the coffee</small></li>
        <li><b>P</b><span>precio</span><small>what you pay for what you get</small></li>
        <li><b>T</b><span>temática</span><small>the vibe, the decoration</small></li>
        <li><b>X</b><span>xclusividad</span><small>how special they make you feel</small></li>
      </ul>
      <ul class="cc-gio">
        <li><span class="cc-gio-b"><i class="bean"></i><i class="bean"></i><i class="bean"></i><i class="bean"></i></span><span>I like it, and can't see how anyone wouldn't</span></li>
        <li><span class="cc-gio-b"><i class="bean"></i><i class="bean"></i><i class="bean"></i><i class="bean off"></i></span><span>I like it, and can see why someone wouldn't</span></li>
        <li><span class="cc-gio-b"><i class="bean"></i><i class="bean"></i><i class="bean off"></i><i class="bean off"></i></span><span>not for me, but I can see why someone would</span></li>
        <li><span class="cc-gio-b"><i class="bean"></i><i class="bean off"></i><i class="bean off"></i><i class="bean off"></i></span><span>not for me, and I can't see who it's for</span></li>
      </ul>
    </section>

    <nav v-if="hasCafes" class="cc-rank" aria-label="Rank the cafés"><span class="cc-rank-l">rank by</span><a v-for="s in sorts" :href="s.Href" :class="{ 'cc-rank-o': true, 'cc-rank-on': s.Active }" rel="nofollow">{{ s.Label }}</a></nav>

    <div v-if="hasCafes" class="cc-list">
      <details v-for="c in cafes" class="cc-card" :id="c.Slug">
        <summary>
          <span class="cc-top"><span class="cc-rank">{{ c.Rank }}</span><span>{{ c.Date }}</span></span>
          <span class="cc-name">{{ c.Name }}</span>
          <span class="cc-where">{{ c.Where }}</span>
          <span class="cc-mark">CPTX <b>{{ c.CPTX }}</b>/4.00</span>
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
