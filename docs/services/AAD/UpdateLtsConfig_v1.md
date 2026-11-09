# UpdateLtsConfig

设置日志配置

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/cnad/config/lts`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    required    string    query    企业项目id
  --enabled
    required    boolean    body    日志配置开关
  --lts_id_info.eps_id
    optional    string    body    企业项目id
  --lts_id_info.lts_attack_stream_id
    optional    string    body    日志流id
  --lts_id_info.lts_group_id
    optional    string    body    日志组id
  --lts_id_info.region
    optional    string    body    region
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD UpdateLtsConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdateLtsConfig/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enabled": true,
    "lts_id_info": {
      "eps_id": 0,
      "lts_attack_stream_id": "189f7711-bc57-46ff-a69d-17168d95c970",
      "lts_group_id": "9189f77-bc57-46ff-a69d-17168d95c970",
      "region": "cn-test-1"
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD UpdateLtsConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
