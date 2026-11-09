# ListCapacityView

云运维中心支持查看应用、子应用、组件或分组下已关联的资源容量详情，按照资源类型展示资源核心数据。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/capacity`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_id
    optional    string    body    **参数解释：**
    用户选择当前应用对应的id值。
    **约束限制：**
    应用、组件和分组ID，有且仅有1个有值。
    **取值范围：**
    字符串，长度24个字符。
    **默认取值：**
    不涉及。
  --component_id
    optional    string    body    **参数解释：**
    用户选择当前组件对应的id值。
    **约束限制：**
    应用、组件和分组ID，有且仅有1个有值。
    **取值范围：**
    字符串，长度24个字符。
    **默认取值：**
    不涉及。
  --domain_id
    optional    string    body    **参数解释：**
    用户登录租户对应的账号ID即租户id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_id
    optional    string    body    **参数解释：**
    用户选择当前分组对应的id值。
    **约束限制：**
    应用、组件和分组ID，有且仅有1个有值。
    **取值范围：**
    字符串，长度24个字符。
    **默认取值：**
    不涉及。
  --provider_obj.[N].provider
    optional    string    body    **参数解释：**
    云服务名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度1到64个字符。
    **默认取值：**
    不涉及。
  --provider_obj.[N].type
    optional    string    body    **参数解释：**
    资源类型名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源类型较多，根据实际业务选择资源类型、常用资源类型如下：
    - cloudservers：弹性云服务器。
    - servers：裸金属服务器。
    - clusters：云容器引擎。
    - instances：云数据库。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListCapacityView --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListCapacityView --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application_id": "6780dec23f1b240bc0295d11",
    "component_id": "6823fb1d2717d06da8804777",
    "domain_id": "string",
    "group_id": "6823fb3a2717d06da880477f",
    "provider_obj": [
      {
        "provider": "ecs",
        "type": "cloudservers"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListCapacityView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].sum_size
    string    **参数解释：**
    硬盘大小总量。
    **取值范围：**
    云服务对应的总内存。
  data.[N].sum_cpu
    string    **参数解释：**
    CPU分配量总量。
    **取值范围：**
    不涉及。
  data.[N].sum_mem
    string    **参数解释：**
    内存分配量总量。
    **取值范围：**
    不涉及。
  data.[N].provider
    string    **参数解释：**
    云服务类型。
    **取值范围：**
    不涉及。
  data.[N].type
    string    **参数解释：**
    云服务资源类型。。
    **取值范围：**
    资源类型较多，根据实际业务选择资源类型、常用资源类型如下：
    - cloudservers：弹性云服务器。
    - servers：裸金属服务器。
    - clusters：云容器引擎。
    - instances：云数据库。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "provider": "ecs",
      "sum_cpu": "17",
      "sum_mem": "39936",
      "type": "cloudservers"
    },
    {
      "provider": "bms",
      "sum_cpu": "0",
      "sum_mem": "0",
      "type": "servers"
    },
    {
      "provider": "evs",
      "sum_size": "1670",
      "type": "volumes"
    },
    {
      "provider": "rds",
      "sum_cpu": "16",
      "sum_mem": "32",
      "sum_size": "370",
      "type": "instances"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
