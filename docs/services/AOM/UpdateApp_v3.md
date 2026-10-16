# UpdateApp

该接口用于修改应用。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`PUT /v1/applications/{{application_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --name
    required    string    body    唯一标识.字符集长度2-64，仅支持字符集：英文字母、数字、下划线、中划线、点
  --description
    optional    string    body    应用描述
  --display_name
    optional    string    body    应用名称.字符集长度2-64，仅支持字符集：中文字符、英文字母、数字、下划线、中划线、点
  --eps_id
    optional    string    body    应用关联的企业项目id。企业级用户必传
  --register_type
    optional    string    body    前端默认是CONSOLE，不需要传参。rest接口无参数是API，有参数只能是：SERVICE_DISCOVERY
```

## 请求示例

1. 执行 `hcloud AOM UpdateApp/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM UpdateApp/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "display_name": "value",
    "eps_id": "value",
    "name": "value",
    "register_type": "value"
  },
  "path": {
    "application_id": "value"
  }
}
```

```bash
hcloud AOM UpdateApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
