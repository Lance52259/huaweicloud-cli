# ListClouddcnSubnetsFilterTags

查询资源实例列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/clouddcn-subnets/resource-instances/filter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的个数
  --offset
    optional    integer    query    分页起始点
  --tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --tags.[N].values.[N]
    optional    array<string>    body    tag的value列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC ListClouddcnSubnetsFilterTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListClouddcnSubnetsFilterTags/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC ListClouddcnSubnetsFilterTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID标识符。
  resources.[N].resource_detail
    object    资源详情。
  resources.[N].tags.[N].key
    string    1.功能说明：标签键
    2.取值范围：最大长度36个unicode字符。 key不能为空。不能包含非打印字符ASCII(0-31)，*,<,>,\,=
  resources.[N].tags.[N].value
    string    1. 功能描述：标签值
    2. 取值范围：每个值最大长度43个unicode字符，可以为空字符串。 不能包含非打印字符ASCII(0-31)，*,<,>,\,=
  resources.[N].resource_name
    string    实例名字。
  total_count
    integer    当前列表中资源数量。
  request_id
    string    本次请求的编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
