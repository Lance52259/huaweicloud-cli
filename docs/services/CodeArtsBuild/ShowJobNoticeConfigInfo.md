# ShowJobNoticeConfigInfo

获取通知信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{job_id}}/notice`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowJobNoticeConfigInfo --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].notice_type
    string    通知类型
  result.[N].enable_map.{*}
    boolean    通知品种开启详情的表
  result.[N].param_config
    string    参数配置
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": [
    {
      "enable_map": {
        "buildJobFail": false,
        "buildJobSuccess": false,
        "deleteJob": false,
        "forbiddenJob": false,
        "updateConfigJob": false
      },
      "notice_type": "DING_TALK",
      "param_config": null
    },
    {
      "enable_map": {
        "buildJobFail": true,
        "buildJobSuccess": true,
        "deleteJob": true,
        "forbiddenJob": true,
        "updateConfigJob": true
      },
      "notice_type": "MAIL",
      "param_config": null
    },
    {
      "enable_map": {
        "buildJobFail": true,
        "buildJobSuccess": true,
        "deleteJob": true,
        "forbiddenJob": true,
        "updateConfigJob": true
      },
      "notice_type": "MESSAGE",
      "param_config": null
    },
    {
      "enable_map": {
        "buildJobFail": false,
        "buildJobSuccess": false,
        "deleteJob": false,
        "forbiddenJob": false,
        "updateConfigJob": false
      },
      "notice_type": "WECOM",
      "param_config": null
    }
  ],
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
