# ListProjectTags

查询特定类型资源的标签集合。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/{{resource_type}}/tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    标签资源类型:
    - instance: 企业路由器实例
    - route-table: 路由表
    - vpc-attachment: VPC连接
    - vgw-attachment: 虚拟网关连接
    - peering-attachment: 对等连接（Peering）连接
    - vpn-attachment: VPN网关连接
    - attachments: 所有连接类型
```

## 请求示例

```bash
hcloud ER ListProjectTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键，不能为空，最大长度127个unicode字符。
  tags.[N].values.[N]
    array<string>    值列表，每个值最大长度255个unicode字符。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "keys",
      "values": [
        "value"
      ]
    },
    {
      "key": "key3",
      "values": [
        "value3",
        "value33"
      ]
    },
    {
      "key": "key1",
      "values": [
        "value1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value2",
        "value22"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
