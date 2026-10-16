# SyncMultiCloudResource

手动从云厂商同步用户资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/multicloud-resources/sync`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vendor
    required    string    body    **参数解释：**
    云厂商信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    - RMS： 华为云。
    - AWS：亚马逊。
    - AZURE：微软。
    - ALI：阿里云。
    - VMWARE：VMware。
    - OPENSTACK：openstack云平台。
    - HCS：Huawei Cloud Stack。
    - OTHER：其他云厂商。
    **默认取值：**
    不涉及。
  --account_id
    optional    string    body    **参数解释：**
    供应商的账户ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud COC SyncMultiCloudResource --cli-profile=profileName --vendor=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    任务id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "d8503bdd-8482-4e69-812e-68600bcc1142"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
