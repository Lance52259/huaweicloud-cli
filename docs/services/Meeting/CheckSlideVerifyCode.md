# CheckSlideVerifyCode

该接口提供校验滑块验证码。服务器收到请求，返回校验结果。用户在前台界面通过滑块操作匹配图形，使得抠图和原图吻合。然后服务器进行校验滑块验证码。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/acs/auth/slideverifycode/check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting CheckSlideVerifyCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CheckSlideVerifyCode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "checkType": 1,
    "clientType": 5,
    "pointX": 203,
    "slideTime": 2000,
    "token": "4aOVWuEenIoLAps5PRwjtkFkFuxCnOf5C",
    "user": "a5a04580p6ph5b3d0d7i1"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting CheckSlideVerifyCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
