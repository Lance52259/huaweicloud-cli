# ShowOutputInfo

获取构建产物详情信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/{{build_no}}/output-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_no
    required    integer    path    构建任务的构建编号，从1开始，每次构建递增1
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowOutputInfo --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result.package_info.project_id
    string    构建任务所在项目的ID
  result.package_info.name
    string    产物名称
  result.package_info.version
    string    产物版本
  result.package_info.package_type
    string    产物类型
  result.package_info.uri
    string    产物路径
  result.package_info.type
    string    类型
  result.package_info.daily_build_number
    string    构建编号，每日从1开始
  result.package_infos.{*}.project_id
    string    构建任务所在项目的ID
  result.package_infos.{*}.name
    string    产物名称
  result.package_infos.{*}.version
    string    产物版本
  result.package_infos.{*}.package_type
    string    产物类型
  result.package_infos.{*}.uri
    string    产物路径
  result.package_infos.{*}.type
    string    类型
  result.package_infos.{*}.daily_build_number
    string    构建编号，每日从1开始
  result.image_infos.{*}.project_id
    string    构建任务所在项目的ID
  result.image_infos.{*}.name
    string    产物名称
  result.image_infos.{*}.version
    string    产物版本
  result.image_infos.{*}.package_type
    string    产物类型
  result.image_infos.{*}.uri
    string    产物路径
  result.image_infos.{*}.type
    string    类型
  result.image_infos.{*}.daily_build_number
    string    构建编号，每日从1开始
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "image_infos": null,
    "package_info": null,
    "package_infos": {
      "additionalProp1": {
        "daily_build_number": "a287e712be6c404ca26e5f69040fa12b",
        "name": "a287e712be6c404ca26e5f69040fa12b",
        "package_type": "a287e712be6c404ca26e5f69040fa12b",
        "project_id": "a287e712be6c404ca26e5f69040fa12b",
        "type": "a287e712be6c404ca26e5f69040fa12b",
        "uri": "a287e712be6c404ca26e5f69040fa12b",
        "version": "a287e712be6c404ca26e5f69040fa12b"
      }
    }
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
