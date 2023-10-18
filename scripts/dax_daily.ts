import $ from "https://deno.land/x/dax@0.35.0/mod.ts";

// run a command
await $`echo 5`; // outputs: 5

const TOKEN='5dc2be5bbea222ab37bc926a7ecb50b6f1de0c35e38b514055c57dae1638e4d1';
// more complex example outputting 1 to stdout and 2 to stderr
const exp_time = Math.floor(Date.now() / 1000 + 60 * 60)
const roomData = await $`curl -H "Content-Type: application/json" 
     -H "Authorization: Bearer ${TOKEN}" 
     -X POST -d 
     '{"properties":{"exp":'${exp_time}'}}' 
     https://api.daily.co/v1/rooms/`.json();

console.log(roomData)
/*
{
  id: "34c1d96a-7b3e-4428-87ce-ac015ea9aa5c",
  name: "62wLj02SR6TvT2dC5teC",
  api_created: true,
  privacy: "public",
  url: "https://freefrom.daily.co/62wLj02SR6TvT2dC5teC",
  created_at: "2023-10-18T08:49:34.000Z",
  config: { exp: 1697622573 }
}
 */

// parallel
//await Promise.all([$`sleep 1 ; echo 1`, $`sleep 2 ; echo 2`, $`sleep 3 ; echo 3`,]);
