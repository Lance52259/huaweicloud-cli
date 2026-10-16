# SaveAsParameterConfigTemplate

实例参数组保存为参数组模板

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations/{{config_id}}/save`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --config_id
    required    string    path    参数模板ID。
  --name
    required    string    body    保存参数组模板的名称。
  --description
    optional    string    body    保存参数组模板的描述。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_id
    string    参数组模板id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_id": "555a65f55388407b82dee93829667052pr14"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
