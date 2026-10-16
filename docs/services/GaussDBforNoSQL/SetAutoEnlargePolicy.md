# SetAutoEnlargePolicy

设置磁盘自动扩容策略。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/disk-auto-expansion`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_ids.[N]
    required    array<string>    body    设置磁盘自动扩容的实例组ID。
  --policy.size
    optional    integer    body    实例通过自动扩容所能达到的存储空间上限,单位：GB。需要大于等于实例购买的存储空间大小，且最大上限不能超过实例当前规格支持的最大存储容量。批量自动扩容时，不支持自定义存储自动扩容上限，默认扩容至所选实例对应的最大存储空间。
  --policy.step
    optional    integer    body    扩容步长（s%），默认为10，支持输入10、15和20。当触发自动扩容的时候，自动扩容当前存储空间的s%（非10倍数向上取整。小数点后四舍五入，默认一次最小100G，账户余额不足时，会导致包年包月实例扩容失败）
  --policy.threshold
    optional    integer    body    触发自动扩容阈值，只支持输入80、85和90。默认阈值为90，即当已使用存储空间达到总存储空间的90%或者可用空间小于10GB时就会触发扩容。
  --switch_option
    optional    string    body    自动扩容开关。
    	“on”，表示开启磁盘自动扩容策略。
    	“off”，表示关闭磁盘自动扩容策略。
    默认值为“on”。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL SetAutoEnlargePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL SetAutoEnlargePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "policy": {
      "size": 1,
      "step": 1,
      "threshold": 1
    },
    "switch_option": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL SetAutoEnlargePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_results.[N].instance_id
    string    **参数解释：**
    实例ID。
    **取值范围：**
    不涉及
  error_results.[N].error_message
    string    **参数解释：**
    错误信息。
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_results": [
    {
      "error_message": "xxxasdas",
      "instance_id": "fsafadsfin02"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
