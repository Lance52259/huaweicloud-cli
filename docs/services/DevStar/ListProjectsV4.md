# ListProjectsV4

获取用户有权限的DevStar存量DevCloud项目列表。
来源包括：1.DevStar创建的DevCloud项目；2.DevStar应用有关联DevCloud项目。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v4/projects`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --keyword
    optional    string    query    搜索关键字,支持按名称和描述搜索，默认null
  --limit
    optional    integer    query    每页显示的条目数量,默认100
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询,默认0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DevStar ListProjectsV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ListProjectsV4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DevStar ListProjectsV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  projects.[N].project_id
    string    项目id
  projects.[N].name
    string    项目名
  projects.[N].region_id
    string    区域编码
  projects.[N].region_name
    string    区域名称
  projects.[N].management_permission
    boolean    管理权限
  projects.[N].is_stock
    boolean    是否是存量项目
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "projects": [
    {
      "is_stock": false,
      "management_permission": true,
      "name": "HDN",
      "project_id": "07c98b2d0b5f42b4ab8bd4d756a9c916",
      "region_id": "cn-north-4",
      "region_name": "北京四"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "keyword : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
