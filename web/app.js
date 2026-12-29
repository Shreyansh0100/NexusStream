'use strict';
const $ = id => document.getElementById(id);
const fmt = n => Number(n || 0).toLocaleString('en-US');
let paused = false, busy = false, timer = null, pendingCommit = null, latestNodes = [];
const mode = () => $('mode').value;
const api = async (path, options={}) => {
  const response = await fetch(path, { ...options, headers: {'Content-Type':'application/json', ...(options.headers||{})}, signal: AbortSignal.timeout(12000) });
  const data = await response.json().catch(()=>({error:'Unexpected server response'}));
  if (!response.ok) throw new Error(data.error || `Request failed (${response.status})`);
  return data;
};
const post = (path, body) => api(`${path}?mode=${mode()}`, {method:'POST', body:JSON.stringify(body)});
const el = (tag, text, cls='') => { const node=document.createElement(tag); node.className=cls; node.textContent=text; return node; };
function updateStatus(data) {
  const split=mode()==='split', expected=split?3:1, leaders=data.filter(n=>n.Role==='Leader'), online=data.filter(n=>n.Role!=='Unavailable');
  const leaderGroups=new Set(leaders.map(n=>n.Group));
  const healthy=leaders.length===expected && leaderGroups.size===expected && online.length===data.length;
  $('status').textContent=healthy?'All replicas reachable':online.length?`${online.length} / ${data.length} replicas reachable · inspect node state`:'No brokers found · start the local studio lab';
  $('health-indicator').className='status-indicator '+(healthy?'healthy':online.length?'degraded':'offline');
  $('connection-label').textContent=online.length?'Local broker connected':'Local lab offline';
  $('updated-at').textContent=`Updated ${new Date().toLocaleTimeString()}`;
}
function renderTopology(data) {
  const root=$('topology'); root.replaceChildren(); const split=mode()==='split';
  const groups=split?3:1;
  for(let group=0;group<groups;group++) {
    const panel=el('div','','raft-group');
    const heading=el('div','','raft-heading'); heading.append(el('b',split?`PARTITION ${group}`:'SHARED RAFT GROUP'),el('span',`${data.filter(n=>n.Group===group&&n.Role!=='Unavailable').length}/3 ONLINE`)); panel.append(heading);
    const nodes=data.filter(n=>n.Group===group);
    const row=el('div','','replica-row');
    for(const node of nodes) {
      const card=el('div','','replica-node '+(node.Role==='Leader'?'is-leader':node.Role==='Unavailable'?'is-offline':'is-follower'));
      card.append(el('div',`N${node.Node}`,'replica-name'),el('b',node.Role==='Unavailable'?'OFFLINE':node.Role.toUpperCase(),'replica-role'),el('small',node.Role==='Unavailable'?'No health response':`TERM ${fmt(node.Term)} · COMMIT ${fmt(node.Commit)}`));
      row.append(card);
    }
    panel.append(row); root.append(panel);
  }
}
function renderNodes(data) {
  const body=$('nodes'); body.replaceChildren();
  for(const node of data) {
    const row=document.createElement('tr');
    row.append(el('td',`${mode()==='split'?`P${node.Group} · `:''}N${node.Node}`));
    row.append(el('td',node.Role,node.Role==='Leader'?'role-leader':node.Role==='Unavailable'?'role-offline':''));
    for(const value of [node.Term,node.Commit,node.Applied]) row.append(el('td',node.Role==='Unavailable'?'—':fmt(value)));
    body.append(row);
  }
}
function renderStats(data) {
  const online=data.filter(n=>n.Role!=='Unavailable'), leaders=data.filter(n=>n.Role==='Leader');
  const expected=mode()==='split'?3:1, complete=leaders.length===expected;
  const counts=new Map();
  for(const leader of leaders) for(const [name,parts] of Object.entries(leader.Topics||{})) counts.set(name,(counts.get(name)||0)+parts.reduce((a,b)=>a+b,0));
  const total=[...counts.values()].reduce((a,b)=>a+b,0), backlog=online.reduce((a,n)=>a+Math.max(0,n.Commit-n.Applied),0);
  const values=[ [ 'Online replicas',`${online.length} / ${data.length}`,'reachable broker processes' ],['Active leaders',`${leaders.length} / ${expected}`,'one per Raft group'],['Retained records',complete?fmt(total):'—','sum of leader partition counts'],['Apply backlog',fmt(backlog),'commit index − applied index'] ];
  const root=$('stats'); root.replaceChildren();
  for(const [label,value,desc] of values){const card=el('div','','metric');card.append(el('span',label),el('b',value),el('small',desc));root.append(card)}
}
async function renderTopics() {
  const root=$('topics'); root.replaceChildren();
  try {
    const topics=await api(`/api/topics?mode=${mode()}`);
    for(const [name,parts] of Object.entries(topics||{})) {
      const card=el('div','','topic-card'); const top=el('div','','topic-top');
      top.append(el('b',name),el('span',`${fmt(parts.reduce((a,b)=>a+b,0))} records`)); card.append(top);
      const bars=el('div','','partition-bars');
      const max=Math.max(1,...parts);
      parts.forEach((count,i)=>{const wrap=el('div','','partition-stat');const bar=el('div','','partition-track');const fill=el('i','','');fill.style.width=`${Math.max(3,count/max*100)}%`;bar.append(fill);wrap.append(el('small',`P${i}`),bar,el('b',fmt(count)));bars.append(wrap)});
      card.append(bars);root.append(card);
    }
    if(!root.children.length) root.append(el('p','No topics found yet. Publish to the events topic or create one.','empty-state'));
  } catch(error) {root.append(el('p',error.message,'empty-state'))}
}
async function refresh() {
  if(paused||busy)return; busy=true;
  try {
    const data=await api(`/api/cluster?mode=${mode()}`); latestNodes=data;
    updateStatus(data); renderStats(data); renderTopology(data); renderNodes(data); await renderTopics();
  } catch(error) {
    $('status').textContent='Cannot reach the local broker lab'; $('health-indicator').className='status-indicator offline'; $('connection-label').textContent='Waiting for local lab';
  } finally {busy=false}
}
function schedule(){if(timer)clearInterval(timer);refresh();timer=setInterval(refresh,2000)}
$('pause').addEventListener('click',()=>{paused=!paused;$('pause').textContent=paused?'Resume':'Pause';$('updated-at').textContent=paused?'Live updates paused':'Resuming live updates';if(!paused)refresh()});
$('mode').addEventListener('change',()=>{pendingCommit=null;$('commit-button').disabled=true;$('consumer-lag').textContent='—';$('consumer-offset').textContent='—';schedule()});
$('publish-form').addEventListener('submit',async event=>{
  event.preventDefault();const result=$('publish-result');result.className='result-box';result.textContent='Sending event to broker…';
  try {const response=await post('/api/publish',{topic:$('topic-input').value.trim(),key:$('event-key').value,value:$('event-value').value,id:`ui-${Date.now()}`});result.classList.add('success');result.textContent=`ACK · topic ${response.topic} · partition ${response.partition} · offset ${response.offset}`;$('consumer-topic').value=$('topic-input').value.trim();refresh();}
  catch(error){result.classList.add('error');result.textContent=`Publish failed · ${error.message}`}
});
$('create-topic').addEventListener('click',async()=>{
  const name=prompt('New topic name (letters, numbers, dot, underscore or hyphen):');if(!name)return;
  try {const created=await post('/api/topics',{topic:name,count:3});$('topic-input').value=created.topic;$('consumer-topic').value=created.topic;$('publish-result').textContent=`Created topic ${created.topic} with ${created.partitions} partitions.`;$('publish-result').className='result-box success';refresh();}
  catch(error){$('publish-result').textContent=`Topic creation failed · ${error.message}`;$('publish-result').className='result-box error'}
});
$('consume-form').addEventListener('submit',async event=>{
  event.preventDefault();const root=$('records');root.replaceChildren();root.append(el('div','Polling broker…','empty-state'));pendingCommit=null;$('commit-button').disabled=true;
  try {
    const topic=$('consumer-topic').value.trim(),group=$('consumer-group').value.trim(),part=Number($('consumer-part').value);
    const result=await post('/api/consume',{topic,group,part});root.replaceChildren();
    $('consumer-lag').textContent=fmt(result.lag);$('consumer-offset').textContent=fmt(result.nextOffset);
    if(!result.records?.length)root.append(el('div','No new records in this partition. Publish an event with a matching key, or try another partition.','empty-state'));
    result.records?.forEach((record,index)=>{const row=el('div','','record-row');const head=el('div','','record-head');head.append(el('b',`OFFSET ${result.nextOffset-result.records.length+index}`),el('span',record.Key?`KEY · ${record.Key}`:'UNKEYED'));row.append(head,el('pre',record.Value));root.append(row)});
    if(result.records?.length){pendingCommit={topic,group,part,offset:result.nextOffset};$('commit-button').disabled=false;}
    $('consume-result').textContent=result.records?.length?`${result.records.length} record(s) fetched. Commit only after processing.`:'Nothing to acknowledge.';
  } catch(error){root.replaceChildren(el('div',`Poll failed · ${error.message}`,'empty-state error-text'));$('consume-result').textContent='Check that the topic exists and the broker is reachable.'}
});
$('commit-button').addEventListener('click',async()=>{
  if(!pendingCommit)return;try{const result=await post('/api/commit',pendingCommit);$('consume-result').textContent=`Committed next offset ${result.committed}. Poll again to continue.`;pendingCommit=null;$('commit-button').disabled=true;$('consumer-offset').textContent=fmt(result.committed);const lag=await post('/api/consume',{topic:$('consumer-topic').value.trim(),group:$('consumer-group').value.trim(),part:Number($('consumer-part').value)});$('consumer-lag').textContent=fmt(lag.lag);}
  catch(error){$('consume-result').textContent=`Commit failed · ${error.message}`}
});
$('copy-drill').addEventListener('click',async()=>{try{await navigator.clipboard.writeText('bash scripts/rehearse.sh');$('copy-status').textContent='Copied. Stop the running studio first, then run it from the NexusStream project root.'}catch{$('copy-status').textContent='Copy unavailable. Command: bash scripts/rehearse.sh'}});
window.addEventListener('resize',()=>{});schedule();
