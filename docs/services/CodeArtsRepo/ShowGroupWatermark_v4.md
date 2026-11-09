# ShowGroupWatermark

获取代码组水印设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/watermark`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowGroupWatermark/v4 --cli-profile=profileName --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  watermark
    boolean    **参数解释：**
    水印设置状态。
    - true，开启水印。
    - false，关闭水印。
  can_update
    boolean    **参数解释：**
    当前用户是否有权限更新水印设置。
    - true，有权限更新。
    - false，无权限更新。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_update": true,
  "watermark": false
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found. Group Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
