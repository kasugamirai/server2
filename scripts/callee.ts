import {AlicePubKey, BobPubKey, Cmd, apiPath, wrapReq} from "./defs.ts";
import {readLines} from "https://deno.land/std@0.204.0/io/read_lines.ts";

// 模拟被叫流程

const wsURLBob = new URL(apiPath)
const sp2 = wsURLBob.searchParams
sp2.append('pubkey', BobPubKey)
sp2.append('timestamp', '123')
sp2.append('sign', 'YWJjZGUK')
sp2.append('role', 'callee')

const wscBob = new WebSocket(wsURLBob)
wscBob.addEventListener('open', ev => {
    console.log('bob wsc open ok:', ev.type)

    const tid = setInterval(() => {
        if (wscBob.readyState === WebSocket.OPEN) {
            wscBob.send('ping')
        } else {
            clearInterval(tid)
        }
    }, 3 * 1000)
})

wscBob.addEventListener('message', ev => {
    const resp = JSON.parse(ev.data)
    console.log('bob msg: ', resp)
})
wscBob.addEventListener('error', ev => {
    console.log("ws conn err", ev.type, new Date())
})
wscBob.addEventListener('close', ev => {
    console.log("ws conn close", ev.type, ev.reason, ev.code, ev.wasClean, new Date())
})

const helpText=`
j: join
r: reject
h: show help
`

// 简易的异步输入事件读取, 执行命令操作. 内置的浏览器API prompt alert等会阻塞住event loop,无法使用
for await (const line of readLines(Deno.stdin)) {
    if (line === 'q') {
        console.log('quitting')
        wscBob.close()
        break
    } else if (line === 'h'){
        console.log(helpText)
    } else if (line === 'j'){
        wscBob.send(wrapReq(Cmd.CmdAcceptChat, {}))
    } else if (line === 'r'){
        wscBob.send(wrapReq(Cmd.CmdRejectChat, {}))
    } else {
        console.log('your input is :', line)
    }
}