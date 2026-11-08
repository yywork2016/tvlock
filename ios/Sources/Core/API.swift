import Foundation

/// 服务端统一信封：`{ code, message, data, requestId }`，与 server/internal/api/response.go 对齐。
/// code == 0 表示成功；40101 表示令牌失效，需要重新登录。
enum APIError: LocalizedError, Equatable {
    case unauthorized
    case server(code: Int, message: String)
    case transport(String)
    case decoding(String)

    var errorDescription: String? {
        switch self {
        case .unauthorized:
            return "登录已过期，请重新登录"
        case let .server(_, message):
            return message.isEmpty ? "服务端返回错误" : message
        case let .transport(text):
            return text
        case let .decoding(text):
            return "数据解析失败：\(text)"
        }
    }
}

/// 让不同的请求体都能塞进同一个发送函数，避免为每个接口写一遍泛型。
struct AnyEncodable: Encodable {
    private let encodeClosure: (Encoder) throws -> Void

    init<T: Encodable>(_ value: T) {
        encodeClosure = { encoder in try value.encode(to: encoder) }
    }

    func encode(to encoder: Encoder) throws {
        try encodeClosure(encoder)
    }
}

/// 只取信封头部的 code/message，忽略 data —— 这样无论 data 是对象、数组还是 null 都能读。
private struct EnvelopeMeta: Decodable {
    let code: Int
    let message: String?
}

private struct Envelope<T: Decodable>: Decodable {
    let code: Int
    let message: String?
    let data: T?
}

/// 极简 REST 客户端：只用 URLSession，不引第三方依赖，方便在别人的 Mac 上直接编译。
struct API {
    var baseURL: URL
    var token: String?

    private static let decoder: JSONDecoder = {
        let decoder = JSONDecoder()
        decoder.keyDecodingStrategy = .convertFromSnakeCase
        return decoder
    }()

    private static let encoder: JSONEncoder = {
        // 请求体不走自动蛇形转换：字段名在 Models.swift 里用 CodingKeys 显式写死，
        // 避免 clientRequestID 这类连续大写被自动转换搞成 client_request_i_d。
        JSONEncoder()
    }()

    private func makeRequest(path: String,
                             method: String,
                             query: [String: String],
                             body: AnyEncodable?) throws -> URLRequest {
        let trimmed = path.hasPrefix("/") ? String(path.dropFirst()) : path
        let url = baseURL.appendingPathComponent(trimmed)
        guard var components = URLComponents(url: url, resolvingAgainstBaseURL: false) else {
            throw APIError.transport("服务地址不合法：\(baseURL.absoluteString)")
        }
        if !query.isEmpty {
            components.queryItems = query.map { URLQueryItem(name: $0.key, value: $0.value) }
        }
        guard let finalURL = components.url else {
            throw APIError.transport("服务地址不合法：\(url.absoluteString)")
        }

        var request = URLRequest(url: finalURL)
        request.httpMethod = method
        request.timeoutInterval = 20
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        if let token, !token.isEmpty {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        if let body {
            request.httpBody = try Self.encoder.encode(body)
        }
        return request
    }

    /// 发请求并只校验信封头部；成功时返回原始 body，交给调用方按具体类型二次解码。
    private func perform(_ request: URLRequest) async throws -> Data {
        let data: Data
        let response: URLResponse
        do {
            (data, response) = try await URLSession.shared.data(for: request)
        } catch {
            throw APIError.transport("连不上服务端：\(error.localizedDescription)")
        }

        guard let http = response as? HTTPURLResponse else {
            throw APIError.transport("服务端没有返回 HTTP 响应")
        }

        guard let meta = try? Self.decoder.decode(EnvelopeMeta.self, from: data) else {
            let text = String(data: data.prefix(160), encoding: .utf8) ?? ""
            throw APIError.transport("HTTP \(http.statusCode) \(text)")
        }

        if meta.code == 40101 || http.statusCode == 401 {
            throw APIError.unauthorized
        }
        guard meta.code == 0 else {
            throw APIError.server(code: meta.code, message: meta.message ?? "")
        }
        return data
    }

    func send<T: Decodable>(_ path: String,
                            method: String = "GET",
                            query: [String: String] = [:],
                            body: AnyEncodable? = nil) async throws -> T {
        let request = try makeRequest(path: path, method: method, query: query, body: body)
        let data = try await perform(request)
        do {
            let envelope = try Self.decoder.decode(Envelope<T>.self, from: data)
            guard let payload = envelope.data else {
                throw APIError.decoding("data 为空")
            }
            return payload
        } catch let error as APIError {
            throw error
        } catch {
            throw APIError.decoding(String(describing: error))
        }
    }

    /// 只关心成功与否的接口（注销、下发指令、错题操作等），不解析 data。
    func sendIgnoringData(_ path: String,
                          method: String = "POST",
                          query: [String: String] = [:],
                          body: AnyEncodable? = nil) async throws {
        let request = try makeRequest(path: path, method: method, query: query, body: body)
        _ = try await perform(request)
    }
}

/// 把用户输入的地址规整成可用的 URL：允许省略 http://，去掉尾部斜杠。
func normalizeBaseURL(_ raw: String) -> URL? {
    var text = raw.trimmingCharacters(in: .whitespacesAndNewlines)
    guard !text.isEmpty else { return nil }
    if !text.lowercased().hasPrefix("http://") && !text.lowercased().hasPrefix("https://") {
        text = "http://" + text
    }
    while text.hasSuffix("/") {
        text.removeLast()
    }
    return URL(string: text)
}
