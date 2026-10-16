# RenewLease

Notebook时长续约接口用于延长运行中的Notebook实例的运行时间。该接口适用于以下场景：用户需要延长Notebook实例的使用时间以完成长时间任务时，可通过此接口延长指定实例的运行时间。使用该接口的前提条件是用户已登录系统并具有操作目标Notebook实例的权限，同时Notebook实例必须处于运行状态。调用该接口后，系统将延长指定Notebook实例的运行时间，用户可继续使用。若用户无权限操作指定实例或Notebook实例未运行，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/notebooks/{{id}}/lease`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Notebook实例ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID），可通过调用[[查询Notebook实例列表接口](https://support.huaweicloud.com/api-modelarts/ListNotebooks.html#section0)](tag:hc)[[查询Notebook实例列表接口](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListNotebooks.html#section0)](tag:hk)获取。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --duration
    optional    integer    query    **参数解释**：续订时长，推荐该参数在leaseReq中配置，若请求参数中包含duration，则忽略leaseReq的值，且实例自动停止类别为定时停止。(单位:毫秒)。
    **约束限制**：不涉及。
    **取值范围**：3600000-259200000。
    **默认取值**：3600000。
  --duration
    optional    integer    body    **参数解释**：定时停止，以当前时刻为起点，运行的时长（到期后自动停止）。单位：毫秒。
    **约束限制**：不涉及。
    **取值范围**：3600000-259200000。
    **默认取值**：3600000。
  --type
    optional    string    body    **参数解释**：自动停止类别。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - TIMING：自动停止。
    - IDLE：空闲停止。
    
    **默认取值**：TIMING。
```

## 请求示例

1. 执行 `hcloud ModelArts RenewLease --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts RenewLease --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "duration": 1,
    "type": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "duration": 1
  }
}
```

```bash
hcloud ModelArts RenewLease --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_at
    integer    **参数解释**：实例创建的时间，UTC毫秒。
    **取值范围**：不涉及。
  duration
    integer    **参数解释**：实例运行时长，以创建时间为起点计算，即“创建时间+duration > 当前时刻”时，系统会自动停止实例。
    **取值范围**：不涉及。
  enable
    boolean    **参数解释**：是否启用自动停止功能。
    **取值范围**：布尔类型：
    - true：启动自动停止功能。
    - false：关闭自动停止功能。
  type
    string    **参数解释**：自动停止类别。
    **取值范围**：枚举类型，取值如下：
    - TIMING：自动停止。
    - IDLE：空闲停止。
  update_at
    integer    **参数解释**：实例最后更新（不包括探活心跳）的时间，UTC毫秒。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_at": 1638841744515,
  "duration": 3600000,
  "enable": true,
  "type": "TIMING",
  "update_at": 1638843018759
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
