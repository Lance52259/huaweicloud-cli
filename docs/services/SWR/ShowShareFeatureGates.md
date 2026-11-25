# ShowShareFeatureGates

查询服务特性开关信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/projects/{{project_id}}/feature-gates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud SWR ShowShareFeatureGates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_experience
    boolean    是否支持体验馆
  enable_hss_service
    boolean    是否支持对接hss服务
  enable_image_scan
    boolean    是否支持镜像扫描
  enable_sm3
    boolean    是否支持国密场景
  enable_image_sync
    boolean    是否支持镜像同步
  enable_cci_service
    boolean    是否支持对接cci服务
  enable_image_label
    boolean    是否支持镜像标签
  enable_pipeline
    boolean    是否支持流水线服务
  enable_authorization_token
    boolean    是否支持增强型临时登录指令。设置为true时，前端获取登录指令时可以选择获取增强型登录指令。
  enable_resource
    boolean    是否支持镜像资源。设置为true时，前端界面显示“镜像资源”页签，可查看镜像中心。
  enable_list_v3
    boolean    是否支持list v3接口
  enable_image_quota
    boolean    是否启用镜像配额
  enable_cosign_signature
    boolean    是否支持展示镜像签名关系
  enable_enterprise_edition_link
    boolean    是否支持展示跳转到企业版的链接
  enable_customize_validity_period
    boolean    是否支持自定义有效期
  swr_util_download_url
    string    swr-utils工具下载链接地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_authorization_token": false,
  "enable_cci_service": false,
  "enable_cosign_signature": true,
  "enable_customize_validity_period": true,
  "enable_enterprise_edition_link": false,
  "enable_experience": false,
  "enable_hss_service": false,
  "enable_image_label": false,
  "enable_image_quota": true,
  "enable_image_scan": true,
  "enable_image_sync": true,
  "enable_list_v3": true,
  "enable_pipeline": false,
  "enable_resource": false,
  "enable_sm3": true,
  "swr_util_download_url": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
