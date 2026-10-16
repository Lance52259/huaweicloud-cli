# UpdateProject

更新项目

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --description
    optional    string    body    项目描述
  --is_core
    optional    boolean    body    是否为核心项目标记
  --status
    optional    string    body    -
  --storage_quota
    optional    integer    body    项目数据容量配额，单位为字节，范围为1073741824-11258999068426240，-1表示无容量限制
  --tags.[N]
    optional    array<string>    body    项目标签
```

## 请求示例

1. 执行 `hcloud eiHealth UpdateProject/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth UpdateProject/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "is_core": true,
    "status": "value",
    "storage_quota": 1,
    "tags": [
      {}
    ]
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth UpdateProject/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
