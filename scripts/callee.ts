import {AlicePubKey, BobPubKey, Cmd, apiPath, wrapReq} from "./defs.ts";
import {readLines} from "https://deno.land/std@0.204.0/io/read_lines.ts";

// 模拟被叫流程

const wsURLBob = new URL(apiPath)
const sp2 = wsURLBob.searchParams
sp2.append('pubkey', BobPubKey)
sp2.append('timestamp', '123')
sp2.append('sign', 'YWJjZGUK')
sp2.append('role', 'callee')

const wsc = new WebSocket(wsURLBob)
wsc.addEventListener('open', ev => {
    console.log('bob wsc open ok:', ev.type)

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
    console.log('bob msg: ', resp)
})
wsc.addEventListener('error', ev => {
    console.log("ws conn err", ev.type, new Date())
})
wsc.addEventListener('close', ev => {
    console.log("ws conn close", ev.type, ev.reason, ev.code, ev.wasClean, new Date())
})

const helpText=`
j: join
r: reject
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
    } else if (line === 'j'){
        wsc.send(wrapReq(Cmd.CmdAcceptChat, {}))
    } else if (line === 'r'){
        wsc.send(wrapReq(Cmd.CmdRejectChat, {}))
    } else if (line === 'rj'){
        wsc.send(wrapReq(Cmd.CmdRestoreCall, {}))
    } else if (line === 'e') {
        wsc.send(wrapReq(Cmd.CmdEndChat, {}))
    } else {
        console.log('your input is :', line)
    }
}