# CreateApplicationComponents

创建组件。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/components`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    body    应用id。
  --name
    required    string    body    名称。
```

## 请求示例

```bash
hcloud COC CreateApplicationComponents --cli-profile=profileName --application_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    CMDB分配的uuid。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"data\": {\n        \"id\": \"68515189375e567c030ae770\",\n        \"name\": \"test44555\",\n        \"code\": null,\n        \"domainId\": \"dc2d76541f754d68a4c8d150262d92c2\",\n        \"applicationId\": \"683ec2a2e9b6551d8d14f0eb\",\n        \"path\": \"6826b1ea5e46017e7b4998dd.6826b1ea5e46017e7b4998de.683ec2a2e9b6551d8d14f0eb.68515189375e567c030ae770\",\n        \"createTime\": \"2025-06-17T11:29:13.549+00:00\",\n        \"updateTime\": \"2025-06-17T11:29:13.549+00:00\"\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
