# ImportData

导入项目数据

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/datas/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --source_project_id
    required    string    body    源项目ID
  --sub_paths.[N]
    required    array<string>    body    导入路径集
  --overwrite
    optional    boolean    body    执行策略（true：全部覆盖，false：全部跳过，默认为true）
  --target_folder
    optional    string    body    目标文件夹
```

## 请求示例

1. 执行 `hcloud eiHealth ImportData/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ImportData/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "overwrite": true,
    "source_project_id": "value",
    "sub_paths": [
      {}
    ],
    "target_folder": "value"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth ImportData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    数据作业ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "94116a6b-1945-4581-b64c-2cea712988ab"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
