# ExecuteScript

执行脚本。

脚本入参、超时时间、执行用户、资源受限
脚本入参支持20个。
单次下发的机器支持200个。
单次批次内机器数量最大10个。
最大批次数量为20批。
脚本输出的日志总量只支持1MB。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/job/scripts/{{script_uuid}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --script_uuid
    required    string    path    脚本UUID
  --execute_batches.[N].batch_index
    required    integer    body    批次索引，从1开始，未校验：最大值
  --execute_batches.[N].rotation_strategy
    required    string    body    暂停继续策略
  --execute_batches.[N].target_instances.[N].region_id
    required    string    body    服务器所属region
  --execute_batches.[N].target_instances.[N].resource_id
    required    string    body    ecs云服务器ID
  --execute_param.execute_user
    required    string    body    脚本执行用户，如：root
  --execute_param.success_rate
    required    number    body    成功率，支持小数点后一位
  --execute_param.timeout
    required    integer    body    超时时间，单位：秒，取值范围待定，5 < timeout < 1800
  --execute_batches.[N].target_instances.[N].agent_sn
    optional    string    body    该参数已废弃，传入该参数不会生效。
  --execute_batches.[N].target_instances.[N].custom_attributes.[N].key
    optional    string    body    自定义属性key
  --execute_batches.[N].target_instances.[N].custom_attributes.[N].value
    optional    string    body    自定义属性的value
  --execute_batches.[N].target_instances.[N].project_id
    optional    string    body    该参数已废弃，传入该参数不会生效。
  --execute_batches.[N].target_instances.[N].provider
    optional    string    body    资源提供者：ECS，不传默认为：ECS。请保证一次执行， 每个实例的provider是一致的。后续扩展CCE等
  --execute_batches.[N].target_instances.[N].type
    optional    string    body    资源提供者下资源类型，不传默认为CLOUDSERVER
    CLOUDSERVER:CLOUDSERVER类型
    约束： 
    -不允许跨type支持
  --execute_param.resourceful
    optional    boolean    body    该参数已废弃，传入该参数不会生效。
  --execute_param.script_params.[N].param_name
    optional    string    body    脚本入参的名称,同一个脚本，参数名不能重复
  --execute_param.script_params.[N].param_order
    optional    integer    body    该参数已废弃，传入该参数不会生效。
  --execute_param.script_params.[N].param_refer.param_id
    optional    string    body    引用参数的唯一主键id
  --execute_param.script_params.[N].param_refer.param_version
    optional    string    body    引用参数的版本号
  --execute_param.script_params.[N].param_refer.refer_type
    optional    string    body    参数引用类型：PARAM_STORE
  --execute_param.script_params.[N].param_value
    optional    string    body    脚本入参的值，默认必填。有引用参数（param_refer不为空）时，允许为空
    1.参数长度为1-4096位
    2.可以包含大写字母、小写字母、数字及特殊字符(_-/.* ?:",=+@#\[{]})
    3.禁止出现连续'.'
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ExecuteScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ExecuteScript --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "execute_batches": [
      {
        "batch_index": 1,
        "rotation_strategy": "PAUSE",
        "target_instances": [
          {
            "agent_sn": "7aec98ca0edd45bc8145005c1892cb3a",
            "custom_attributes": [
              {
                "key": "1kkkkkk",
                "value": "1lhkjh"
              }
            ],
            "project_id": "1076d5e8a93f4fd383ad8b40498fcf7d",
            "provider": "string",
            "region_id": "cn-north-a",
            "resource_id": "66006c8e-dc6b-45bb-a65b-6f8a3700392f",
            "type": "CLOUDSERVER"
          }
        ]
      }
    ],
    "execute_param": {
      "execute_user": "root",
      "resourceful": true,
      "script_params": [
        {
          "param_name": "value",
          "param_order": 0,
          "param_refer": {
            "param_id": "LOW",
            "param_version": "v1.0.0",
            "refer_type": "string"
          },
          "param_value": "test"
        }
      ],
      "success_rate": 100,
      "timeout": 30
    }
  },
  "path": {
    "script_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ExecuteScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    execute_uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "SCT2023083109562601af694bf"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "COC.00040701",
  "error_msg": "error_msg"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
