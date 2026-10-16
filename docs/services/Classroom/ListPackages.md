# ListPackages

查询当前租户的习题库列表

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`POST /v1/assemble/package/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --filter.name
    optional    string    body    需查询的习题库名称
  --filter.tag_names.[N]
    optional    array<string>    body    标签名称列表
  --page_size
    optional    integer    body    每页数量
  --start_index
    optional    integer    body    起始页
```

## 请求示例

1. 执行 `hcloud Classroom ListPackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ListPackages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filter": {
      "name": "value",
      "tag_names": [
        {}
      ]
    },
    "page_size": 1,
    "start_index": 1
  }
}
```

```bash
hcloud Classroom ListPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    习题库数量
  data.[N].id
    string    习题库id
  data.[N].name
    string    习题库名称
  data.[N].tag_name
    string    标签名称
  data.[N].school
    string    学习名称
  data.[N].teacher_name
    string    教师名称
  data.[N].order_count
    integer    租户习题库编号
  data.[N].image_url
    string    背景图url
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "57a26ffb35a011ed8895fa163eb30021",
      "image_url": null,
      "name": "test1",
      "order_count": 1,
      "school": "school",
      "tag_name": "数据结构",
      "teacher_name": "teacher"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CM.0003",
  "error_msg": "请求参数有误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CM.0001",
  "error_msg": "请求被拒绝访问"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CM.0000",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
