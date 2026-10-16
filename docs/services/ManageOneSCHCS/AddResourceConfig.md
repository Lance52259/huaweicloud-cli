# AddResourceConfig

新增应用资源配置信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications/resource-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --order
    required    integer    body    应用资源列表页签顺序，默认为0。
  --params
    required    string    body    配置信息。
  --resource_type
    required    string    body    资源类型（用户想要在应用增加的资源类型，如CLOUD_VOLUME）。
  --show
    required    boolean    body    是否展示。
  --cmdb_url
    optional    string    body    cmdb接口URL(请求cmdb接口查询资源信息的URL)。
  --extend_params
    optional    string    body    扩展信息(用户自定义，暂时未使用)。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS AddResourceConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS AddResourceConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cmdb_url": "value",
    "extend_params": "value",
    "order": 1,
    "params": "value",
    "resource_type": "value",
    "show": true
  }
}
```

```bash
hcloud ManageOneSCHCS AddResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_type": "CLOUD_ORACLE"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
