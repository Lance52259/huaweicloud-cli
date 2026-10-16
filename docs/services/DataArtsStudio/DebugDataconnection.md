# DebugDataconnection

测试创建数据连接

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/data-connections/validation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间id
  --dw_config
    required    object    body    连接动态变化配置项，每种连接略有区别，建议在界面进行调试
  --dw_name
    required    string    body    数据连接名称
  --dw_type
    required    string    body    数据连接类型
  --agent_id
    optional    string    body    代理id（若使用代理连接则必填）
  --agent_name
    optional    string    body    代理名称id（若使用代理连接则必填）
  --description
    optional    string    body    连接描述信息
  --dw_category
    optional    string    body    标签信息
  --env_type
    optional    integer    body    0：开发模式 1：生产模式。默认为0
  --supportService
    optional    integer    body    1：cdm 2：数据架构 4:数据开发 8：数据质量 16：数据目录 32：数据安全 64：数据服务
```

## 请求示例

1. 执行 `hcloud DataArtsStudio DebugDataconnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio DebugDataconnection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_id": "value",
    "agent_name": "value",
    "description": "value",
    "dw_category": "value",
    "dw_config": "value",
    "dw_name": "value",
    "dw_type": "value",
    "env_type": 1,
    "supportService": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio DebugDataconnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
