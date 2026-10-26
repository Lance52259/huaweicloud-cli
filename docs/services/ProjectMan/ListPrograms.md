# ListPrograms

查询项目空间列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --is_watched
    optional    boolean    query    是否关注，false 未关注， true 已关注
  --limit
    optional    integer    query    查询项目空间列表数目，最大为100
  --offset
    optional    integer    query    查询项目空间列表偏移量
  --search
    optional    string    query    模糊查询项目空间名称或者描述
  --sort_dir
    optional    string    query    排序顺序ASC,DESC
  --sort_key
    optional    string    query    排序字段,支持name,created_time排序，
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ListPrograms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListPrograms --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "is_watched": true,
    "limit": 1,
    "offset": 1,
    "search": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ListPrograms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  programs.[N]
    array<string>    列表模式下项目空间实例
  total
    integer    项目空间总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
