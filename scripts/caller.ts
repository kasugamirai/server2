import {AlicePubKey, BobPubKey, Cmd, apiPath, wrapReq} from "./defs.ts";
import {readLines} from "https://deno.land/std@0.204.0/io/read_lines.ts";

// 模拟主叫流程
const wsURLAlice = new URL(apiPath)
const sp = wsURLAlice.searchParams
sp.append('pubkey', AlicePubKey)
sp.append('timestamp', '123')
sp.append('sign', 'YWJjZGUK')
sp.append('role', 'caller')

const wsc = new WebSocket(wsURLAlice)
wsc.addEventListener('open', ev => {
    console.log('wsc open ok:', ev.type)
    const tid = setInterval(() => {
        if (wsc.readyState === WebSocket.OPEN) {
            wsc.send('ping')
        } else {
            clearInterval(tid)
        }
    }, 3 * 1000)
})

wsc.addEventListener('message', ev => {
    const resp = JSON.parse(ev.data)
    console.log('on msg: ', resp)
    if (resp.cmd === Cmd.CmdCreateChat && resp.data?.content != null ) {
        console.log('create room ok')
    }
})
wsc.addEventListener('error', ev => {
    console.log("ws conn err", ev.type, new Date())
})
wsc.addEventListener('close', ev => {
    console.log("ws conn close", ev.type, ev.reason, ev.code, ev.wasClean, new Date())
})

const helpText=`
c: create
x: cancel
e: end
rj: rejoin
h: show help
`
console.log(helpText)

// 简易的异步输入事件读取, 执行命令操作. 内置的浏览器API prompt alert等会阻塞住event loop,无法使用
for await (const line of readLines(Deno.stdin)) {
    if (line === 'q') {
        console.log('quitting')
        wsc.close()
        break
    } else if (line === 'h'){
        console.log(helpText)
    } else if (line === 'c'){
        wsc.send(wrapReq(Cmd.CmdCreateChat, {
            display_name: 'alice',
            avatar_url: '',
            created_at: 123,
            peer_pubkey: BobPubKey,
        }))
    } else if (line === 'e'){
        wsc.send(wrapReq(Cmd.CmdEndChat, {}))
    } else if (line === 'rj'){
        wsc.send(wrapReq(Cmd.CmdRestoreCall, {}))
    } else if (line === 'x'){
        wsc.send(wrapReq(Cmd.CmdCancelChat, {
            reason: '就是开不了口让她知道'
        }))
    } else {
        console.log('your input is :', line)
    }
}