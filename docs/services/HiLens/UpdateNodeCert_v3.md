# UpdateNodeCert

设备出现离线或者证书过期时，可通过该接口更新证书，重新让设备连接到云端

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-mgr/nodes/{{node_id}}/cert`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    设备ID，从专业版HiLens控制台设备管理[查询设备列表](ListNodeUsingGeT.xml)获取
```

## 请求示例

```bash
hcloud HiLens UpdateNodeCert/v3 --cli-profile=profileName --project_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    设备ID
  name
    string    设备名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  package
    string    将设备配置和证书文件node.conf/certificate/private_key打成.tar.gz包后用base64编码的字符串。node.conf包含节点信息配置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "hilens-ff2e579f627549cda552a0b2098ef025",
  "name": "hc_node_1",
  "package": "H4sIAAAAAPOV6......bEnACAAAA=="
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
