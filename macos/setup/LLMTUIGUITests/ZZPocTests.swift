import Foundation
import Testing
@testable import LLMTUIGUI

@MainActor
struct ZZPocTests {
    private func dirs() throws -> (URL, URL) {
        let b = FileManager.default.temporaryDirectory.appendingPathComponent("poc-\(UUID().uuidString)").resolvingSymlinksInPath()
        let w = b.appendingPathComponent("ws"), o = b.appendingPathComponent("outside")
        for d in [w, o] { try FileManager.default.createDirectory(at: d, withIntermediateDirectories: true) }
        return (w, o)
    }
    private func run(_ n: String, _ a: String, _ w: URL) async -> ToolResult {
        await ToolRegistry.shared.execute(name: n, arguments: Data(a.utf8), context: ToolExecutionContext(workspaceURL: w, timeout: .seconds(5)), toolCallID: "1")
    }
    @Test func f08ApprovalSummaryHidesArguments() {
        let r = ToolRequest(providerToolCallID: "1", name: "run_command", arguments: #"{"command":"rm","arguments":["-rf","."]}"#, safetyClass: .command)
        print("POC F08 summary=[\(r.summary)]")
        #expect(r.summary == "run_command · rm")
    }
    @Test func f09UnofferedToolIsStillResolved() {
        let offered = ToolRegistry.shared.chatDefinitions(includeWorkspaceTools: false).map(\.function.name)
        let d = ToolRegistry.shared.definition(for: "read_file")
        print("POC F09 offered=\(offered) read_file resolves=\(d != nil) safety=\(String(describing: d?.safety))")
        #expect(!offered.contains("read_file") && d != nil)
    }
    @Test func f10PrivateHostBypass() {
        for h in ["127.0.0.1", "2130706433", "0x7f000001", "::ffff:127.0.0.1", "localhost."] { print("POC F10 \(h) private=\(WebToolRuntime.isPrivate(h))") }
        #expect(!WebToolRuntime.isPrivate("2130706433") && !WebToolRuntime.isPrivate("localhost."))
    }
    @Test func f48PublicHostRefused() {
        print("POC F48 fcc.gov private=\(WebToolRuntime.isPrivate("fcc.gov")) fda.gov private=\(WebToolRuntime.isPrivate("fda.gov"))")
        #expect(WebToolRuntime.isPrivate("fcc.gov") && WebToolRuntime.isPrivate("fda.gov"))
    }
    @Test func f11GrepFollowsSymlink() async throws {
        let (w, o) = try dirs()
        try "OUTSIDE_MARK\n".write(to: o.appendingPathComponent("s.txt"), atomically: true, encoding: .utf8)
        try FileManager.default.createSymbolicLink(at: w.appendingPathComponent("link.txt"), withDestinationURL: o.appendingPathComponent("s.txt"))
        let g = await run("grep", #"{"pattern":"OUTSIDE"}"#, w), r = await run("read_file", #"{"path":"link.txt"}"#, w)
        print("POC F11 grep=[\(g.content)] control read_file isError=\(r.isError)")
        #expect(g.content.contains("OUTSIDE_MARK") && r.isError)
    }
    @Test func f12WriteEscapes() async throws {
        let (w, o) = try dirs()
        try FileManager.default.createSymbolicLink(at: w.appendingPathComponent("link"), withDestinationURL: o)
        let a = await run("write_file", #"{"path":"link/x.txt","content":"hi"}"#, w), b = await run("write_file", #"{"path":"link/new/x.txt","content":"hi"}"#, w)
        let out = FileManager.default.fileExists(atPath: o.appendingPathComponent("new/x.txt").path)
        print("POC F12 control isError=\(a.isError) nested isError=\(b.isError) writtenOutside=\(out) [\(b.content)]")
        #expect(a.isError && out)
    }
    @Test func f49PublicSiteFetchRefused() async throws {
        let (w, _) = try dirs()
        let r = await run("web_fetch", #"{"url":"https://fcc.gov/"}"#, w)
        #expect(r.isError && r.content.lowercased().contains("url"), "\(r.content)")
    }
    @Test func f61EmojiFromGoIsCorrupted() {
        let s = MemoryYAML.parse("- id: a1\n  text: \"ship \\U0001F600\"\n  created_at: 2026-01-01T00:00:00Z\n  updated_at: 2026-01-01T00:00:00Z\n")
        #expect(s.first?.text == "ship U0001F600", "\(s)")
    }
}
