# CreateDrugModel

创建模型

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/drug-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file.source
    required    string    body    模型数据文件来源
  --file.url
    required    string    body    文件URL，用户私有数据中心为项目路径、公共数据场景为obs地址
  --name
    required    string    body    模型名称，取值范围：[5,32]，允许大小写字母、数字、下划线(_)、中划线(-)和空格,只能以字母开头
  --type
    required    string    body    模型类型
  --base_model_id
    optional    string    body    基模型id
  --description
    optional    string    body    模型描述信息
  --file.eihealth_project_id
    optional    string    body    模型文件所在项目id，仅文件为数据中心时填写
  --shareable
    optional    boolean    body    是否打开组织共享
```

## 请求示例

1. 执行 `hcloud eiHealth CreateDrugModel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugModel/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "base_model_id": "value",
    "description": "value",
    "file": {
      "eihealth_project_id": "value",
      "source": "value",
      "url": "value"
    },
    "name": "value",
    "shareable": true,
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateDrugModel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    模型id
  limit_concurrency
    integer    限制的并发量
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
  "limit_concurrency": 50
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
