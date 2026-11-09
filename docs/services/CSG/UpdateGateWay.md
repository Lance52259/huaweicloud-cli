# UpdateGateWay

更新云储存网关。
- 允许更新云储存网关描述或场地信息。

- 云服务：CSG（CSG）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/gateway/{{gateway_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway_id
    required    string    path    云储存网关ID
  --name
    optional    string    body    云储存网关名称
```

## 请求示例

```bash
hcloud CSG UpdateGateWay --cli-profile=profileName --project_id=value --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  requestId
    string    requestId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "测试站点"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
