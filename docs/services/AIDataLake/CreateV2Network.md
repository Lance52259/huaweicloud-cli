# CreateV2Network

创建网络配置，该工作空间下的资源都将使用该网络配置。此接口是同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/networks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --cidr_in_vpc
    optional    string    body    **参数解释**：路由网段范围，标准的IPv4格式。
    **取值范围**：允许网段为10.0.0.0~10.255.0.0/8~22,172.16.0.0~172.31.0.0/12~22,192.168.0.0~192.168.0.0/16~22。
```

## 请求示例

```bash
hcloud AIDataLake CreateV2Network --cli-profile=profileName --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    -
  vpc_cidr
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
  "vpc_cidr": "10.0.0.0/8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
