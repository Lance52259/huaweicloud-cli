# SetUserProfileImage

为企业内的用户设置头像（只允许管理员调用）

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/abs/profile-images/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --user_id
    required    string    path    设置头像的企业用户id
  --file
    required    file    formData    上传的头像图片，图片文件不超过10MB，尺寸不超过4096*4096
```

## 请求示例

1. 执行 `hcloud Meeting SetUserProfileImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetUserProfileImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud Meeting SetUserProfileImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
