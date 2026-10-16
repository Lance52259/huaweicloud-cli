# ShowLastSyncStatus

查询多云资源云厂商最新同步状态。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/multicloud-resources/last-sync-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vendor
    required    string    query    **参数解释：**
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
```

## 请求示例

```bash
hcloud COC ShowLastSyncStatus --cli-profile=profileName --vendor=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释：**
    任务id。
    **取值范围：**
    不涉及。
  data.status
    string    **参数解释：**
    同步状态。
    **取值范围：**
    - waiting：待启动。
    - running：同步中。
    - success：同步成功。
    - failed：同步失败。
  data.domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    不涉及。
  data.job_name
    string    **参数解释：**
    任务名称。
    **取值范围：**
    不涉及。
  data.start_time
    string    **参数解释：**
    开始时间，格式为时间戳。
    **取值范围：**
    不涉及。
  data.end_time
    string    **参数解释：**
    结束时间，格式为时间戳。
    **取值范围：**
    不涉及。
  data.cost
    integer    **参数解释：**
    同步资源耗时总数。
    **取值范围：**
    不涉及。
  data.detail
    string    **参数解释：**
    同步资源执行结果详情。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "cost": 148494,
    "detail": "{\"1189717491838014\":\"ak or sk verification failed.\",\"1954412127341504\":\"ak or sk verification failed.\",\"ddddddd\":\"ak or sk verification failed.\",\"dddddddddddd\":\"ak or sk verification failed.\"}",
    "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "end_time": 1751050050996,
    "id": "80d6af1c-9e1b-46a3-8a04-38c1d278e6d2",
    "job_name": "ManualSyncAliResourceJob",
    "start_time": 1751049902502,
    "status": "failed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
