# AddDrugDatabaseFile

数据库追加文件

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/drug/databases/{{database_id}}/data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_id
    required    string    path    数据库id
  --file.source
    required    string    body    数据库文件来源
  --file.url
    required    string    body    文件URL，用户私有数据中心为项目路径、公共数据场景为obs地址
  --description
    optional    string    body    数据库描述
  --file.eihealth_project_id
    optional    string    body    数据库文件所在项目id，仅文件为数据中心时填写
```

## 请求示例

1. 执行 `hcloud eiHealth AddDrugDatabaseFile/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth AddDrugDatabaseFile/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "file": {
      "eihealth_project_id": "value",
      "source": "value",
      "url": "value"
    }
  },
  "path": {
    "database_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth AddDrugDatabaseFile/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
