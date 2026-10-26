# ListReferences

获取签名镜像关联的被签名镜像版本列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/{{tag}}/references`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --tag
    required    string    path    签名镜像的版本号
  --limit
    optional    integer    query    返回条数。如果不传该参数默认返回10条记录，最大支持10条记录
  --marker
    optional    string    query    分页查询时的起始标记，接口的返回值next_marker为下一次查询的起始标记
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR ListReferences --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListReferences --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "namespace": "value",
    "repository": "value",
    "tag": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR ListReferences --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  next_marker
    string    下一次分页查询的起始ID。如果未返回该值，则表示数据已查询完毕
  has_more
    boolean    分页查询时表示是否还有下一页的数据
  tags.[N]
    array<string>    镜像版本列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "has_more": true,
  "next_marker": "Mjk3ODcwOjA=",
  "tags": [
    "latest"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
