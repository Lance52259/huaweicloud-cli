# CreateDrugDatabase

创建数据库

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/drug/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --columns.[N]
    required    array<string>    body    数据文件列名
  --file.source
    required    string    body    数据库文件来源
  --file.url
    required    string    body    文件URL，用户私有数据中心为项目路径、公共数据场景为obs地址
  --name
    required    string    body    数据库名称，长度为5-32个字符，首位需以小写英文字母开头，仅可以使用小写字母、数字、下划线“_”和中划线“-”
  --css_id
    optional    string    body    css集群id
  --description
    optional    string    body    数据库描述
  --file.eihealth_project_id
    optional    string    body    数据库文件所在项目id，仅文件为数据中心时填写
  --shareable
    optional    boolean    body    是否打开组织共享
```

## 请求示例

1. 执行 `hcloud eiHealth CreateDrugDatabase/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugDatabase/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "columns": [
      {}
    ],
    "css_id": "value",
    "description": "value",
    "file": {
      "eihealth_project_id": "value",
      "source": "value",
      "url": "value"
    },
    "name": "value",
    "shareable": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateDrugDatabase/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    数据库id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
