# ListAvailabilityZone

查询支持创建企业路由器实例的可用区列表，当可用区状态为available时，表示可以创建企业路由器实例。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/availability-zones`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    string    query    企业路由器ID
```

## 请求示例

```bash
hcloud ER ListAvailabilityZone --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zones.[N].code
    string    可用区编码
  availability_zones.[N].state
    string    可用区是否可用available|unavailable
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zones": [
    {
      "code": "az1",
      "state": "available"
    },
    {
      "code": "az2",
      "state": "unavailable"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
