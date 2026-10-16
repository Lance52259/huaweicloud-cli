# ShowFactoryJobDependInstances

提供对外接口，查看作业的上下游依赖关系及责任人。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/jobs/{{job_name}}/depend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --job_name
    required    string    path    作业名称。指定要查询上下游依赖关系的目标作业名称。
    作业名称在创建作业时由用户指定，可通过"查询作业列表"接口获取。
  --relation
    optional    string    query    查询的依赖方向。用于指定查询作业的直接上游、直接下游或同时查询上下游关系。
    取值范围：
    - parent：查询直接上游作业，即当前作业依赖的作业。
    - child：查询直接下游作业，即依赖当前作业的作业。
    - both：同时查询直接上游和直接下游作业。
    默认取值：both
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowFactoryJobDependInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowFactoryJobDependInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_name": "value",
    "project_id": "value"
  },
  "query": {
    "relation": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowFactoryJobDependInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].job_name
    string    依赖的作业名称。
  [N].job_path
    string    依赖的作业所在目录路径。作业在根目录下返回"/"。
  [N].depend_layer
    string    当前作业与查询目标作业的依赖关系方向。
    取值范围：
    - parent：当前作业是查询目标作业的上游作业。
    - child：当前作业是查询目标作业的下游作业。
  [N].workspace_name
    string    依赖的作业所在的工作空间名称。
  [N].owner
    string    作业责任人。创建作业时指定的作业负责人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "depend_layer": "child",
    "job_name": "job_1",
    "job_path": "/depend",
    "owner": "zhangsan",
    "workspace_name": "default"
  },
  {
    "depend_layer": "child",
    "job_name": "job_4",
    "job_path": "/depend",
    "owner": "lisi",
    "workspace_name": "default"
  },
  {
    "depend_layer": "parent",
    "job_name": "job_3",
    "job_path": "/depend",
    "owner": "wangwu",
    "workspace_name": "default"
  },
  {
    "depend_layer": "parent",
    "job_name": "job_5",
    "job_path": "/depend",
    "owner": "zhaoliu",
    "workspace_name": "default"
  },
  {
    "depend_layer": "parent",
    "job_name": "job_root_pan",
    "job_path": "/",
    "owner": "tianqi",
    "workspace_name": "default"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.5504",
  "error_msg": "The relation value [invalid] is illegal and currently only supports parent, child, and both."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
