<template>
<AppLayout :pageTitle="pageTitle" :description="'The loops I run around Tallinn, drawn as closed circuits: no start, no finish, no times. Just the shape, the distance and what I pass on the way.'" :canonicalURL="canonical" :lang="'en'" :ogType="'website'">
  <div class="list-container addons runs">
    <p class="addons-crumb"><a href="/archives/">archives</a> / runs</p>
    <h1 class="addons-title">runs</h1>
    <p class="addons-intro">The loops I run around Tallinn, drawn as closed circuits: no start, no finish, no times. Just the shape, the distance and what I pass on the way. They are the logbook of a longer plan: <a href="/pockets/workbench/every-street/">running every street in Tallinn</a>.</p>
    <p class="hm-stats">{{ stats }}</p>

    <div v-if="hasWhole">
      <h2 class="addons-sub">every street so far</h2>
      <figure class="rn-map" v-html="whole"></figure>
      <p class="rn-credit">{{ wholeStats }} · the streets I have run in orange · map data © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a></p>
      <h2 class="addons-sub">the loops</h2>
    </div>

    <p v-if="empty" class="addons-intro">No loops yet.</p>
    <div class="rn-grid">
      <a v-for="r in runs" class="rn-card" :href="r.Href" :title="r.Label">
        <span class="rn-shape-box" v-html="r.Shape"></span>
        <span class="rn-title">{{ r.Title }}</span>
        <span class="rn-km">{{ r.Km }} km</span>
      </a>
    </div>

    <h2 class="addons-sub">how these maps are made</h2>
    <ul class="rn-how">
      <li>I record each run with <a href="https://opentracksapp.com/">OpenTracks</a> on my phone. The recording stays with me; it never reaches this site.</li>
      <li>A small script joins the end of the run to its beginning, so every loop is a closed line with no start, no finish and no time of day, and smooths it a little.</li>
      <li>The streets, parks and sea around the loop come from <a href="https://www.openstreetmap.org/">OpenStreetMap</a>. They are fetched once, when the run is added, and kept with it; the map is drawn on this server, so your browser loads nothing from anyone else.</li>
      <li>The numbered places are things I pass on the way, with their Wikipedia article when there is one.</li>
      <li>The map at the top puts every loop together: a street counts as run when a loop passes within 15 metres of it, and only the streets are coloured, never the loops themselves, so the map shows where I have been without showing where every run begins. Guessed stretches, where a recording stopped early, never count.</li>
    </ul>
    <p class="rn-credit">map data © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a></p>
  </div>
</AppLayout>
</template>
