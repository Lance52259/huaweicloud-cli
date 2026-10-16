# UpdateObsBucketAuthority

OBS桶授权及取消授权

- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`PUT /v2/rtc-ops/buckets/authentication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --bucket
    required    string    body    OBS桶名
  --location
    required    string    body    查询bucket所在的region
    - cn-north-4
    - cn-north-1
    - cn-north-5
    - cn-north-6
    - cn-south-1
    - cn-east-2
  --operation
    required    integer    body    操作，1-授权；0-取消授权
  --project_id
    optional    string    body    租户华为云账号projectid
```

## 请求示例

```bash
hcloud CloudRTC UpdateObsBucketAuthority/v2 --cli-profile=profileName --bucket=value --location=value --operation=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
