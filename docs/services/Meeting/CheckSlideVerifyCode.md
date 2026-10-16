# CheckSlideVerifyCode

该接口提供校验滑块验证码。服务器收到请求，返回校验结果。用户在前台界面通过滑块操作匹配图形，使得抠图和原图吻合。然后服务器进行校验滑块验证码。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/acs/auth/slideverifycode/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clientType
    required    integer    body    登录客户端类型。
    * 0：Web客户端类型
    * 5：PC客户端
    * 6：移动客户端
  --pointX
    required    integer    body    抠出图形的X轴坐标。
  --slideTime
    required    integer    body    滑动时间，单位ms。
  --token
    required    string    body    验证码Token字符串。通过[[发送滑块验证码](https://support.huaweicloud.com/api-meeting/meeting_21_0100.html)](tag:hws)[[发送滑块验证码](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0100.html)](tag:hk) 接口获取。
  --user
    required    string    body    必须和发送验证码时带的用户身份信息相同。
  --checkType
    optional    integer    body    校验类型。默认值：0。
    * 0：登录；
    * 1：忘记密码;
```

## 请求示例

1. 执行 `hcloud Meeting CheckSlideVerifyCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CheckSlideVerifyCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "checkType": 1,
    "clientType": 1,
    "pointX": 1,
    "slideTime": 1,
    "token": "value",
    "user": "value"
  }
}
```

```bash
hcloud Meeting CheckSlideVerifyCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  token
    string    访问Token字符串。
  expire
    integer    过期时间，单位：秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expire": 60,
  "token": "SsKBkZnH9waKRVXj4bjDwfgHWUl1C1Sez"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
