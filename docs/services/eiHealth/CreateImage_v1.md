# CreateImage

创建镜像

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --name
    required    string    body    镜像名称
  --tag
    required    string    body    镜像版本
  --chip_type
    optional    string    body    -
  --description
    optional    string    body    描述信息
  --type
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud eiHealth CreateImage/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateImage/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "chip_type": "value",
    "description": "value",
    "name": "value",
    "tag": "value",
    "type": "value"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateImage/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    镜像id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "fce1376b-72f9-4d15-9f95-9b533cb96fda"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
