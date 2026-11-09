# CreateDrugDatabase

创建数据库

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/drug/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateDrugDatabase/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugDatabase/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "columns": [
      {}
    ],
    "css_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
    "description": "database description",
    "file": {
      "eihealth_project_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "source": "public",
      "url": "project:/test/url.csv"
    },
    "name": "database_name",
    "shareable": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateDrugDatabase/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
