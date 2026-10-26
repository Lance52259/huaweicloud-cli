# ShowAppAccessKeyList

查询应用的访问密钥列表

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/apps/{{app_id}}/access-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --key_name
    optional    string    query    访问密钥名称
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询默认值为0
  --sort_dir
    optional    string    query    排序方向，支持以下值：
    - **DESC** : 降序（默认）
    - **ASC** : 升序
  --sort_key
    optional    string    query    排序属性，目前支持以下属性：
    - **create_time** : 应用的创建时间（默认）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPCS ShowAppAccessKeyList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowAppAccessKeyList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "key_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPCS ShowAppAccessKeyList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].access_key_id
    string    访问密钥ID
  result.[N].key_name
    string    访问密钥名称
  result.[N].access_key
    string    访问密钥AK
  result.[N].app_name
    string    访问密钥所属的应用名称
  result.[N].status
    string    访问密钥状态
  result.[N].create_time
    integer    应用的创建时间，UNIX时间戳，单位毫秒
  result.[N].download_time
    integer    下载时间
  result.[N].is_downloaded
    boolean    是否下载
  result.[N].is_imported
    boolean    是否导入
  total_num
    integer    满足条件的密钥总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "access_key": "string",
      "access_key_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "app_name": "test_app",
      "create_time": 1702181694618,
      "is_downloaded": true,
      "is_imported": false,
      "key_name": "test",
      "status": "enable"
    }
  ],
  "total_num": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
