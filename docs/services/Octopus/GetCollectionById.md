# GetCollectionById

获取导入任务详情

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/import-records/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    收集任务ID，以DCL开头加13位数字
```

## 请求示例

```bash
hcloud Octopus GetCollectionById --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info
    string    -
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    -
  payload.item
    string    收集任务详情明细
  payload.item.create_at
    integer    导入任务创建时间，UTC标准时间毫秒时间戳
  payload.item.data_source
    string    导入数据数据源
  payload.item.dcl_id
    string    导入任务dclid
  payload.item.id
    string    导入任务id
  payload.item.import_config
    string    导入任务配置
  payload.item.import_config.agreement_confirm
    boolean    是否同意协议
  payload.item.import_config.desensitize_processor_config
    string    脱敏处理任务
  payload.item.import_config.desensitize_processor_config.envs
    array    环境变量，最多十组
  payload.item.import_config.desensitize_processor_config.envs.key
    string    环境变量键，不能重复，配置环境变量时此项必填
  payload.item.import_config.desensitize_processor_config.envs.value
    string    环境变量值，配置环境变量时此项必填
  payload.item.import_config.desensitize_processor_config.processor_id
    integer    算子id，配置算子时此项必填
  payload.item.import_config.desensitize_processor_config.resource_spec
    string    资源规格，配置算子时此项必填，示例：1Core_4GiB。具体获取方式可参考“查询可用资源规格“接口
  payload.item.import_config.is_select_all_packages
    boolean    是否选择所有数据包
  payload.item.import_config.opendata_processor_config
    string    转opendata处理任务
  payload.item.import_config.opendata_processor_config.envs
    array    环境变量，最多十组
  payload.item.import_config.opendata_processor_config.envs.key
    string    环境变量键，不能重复，配置环境变量时此项必填
  payload.item.import_config.opendata_processor_config.envs.value
    string    环境变量值，配置环境变量时此项必填
  payload.item.import_config.opendata_processor_config.processor_id
    integer    算子id，配置算子时此项必填
  payload.item.import_config.opendata_processor_config.resource_spec
    string    资源规格，配置算子时此项必填，示例：1Core_4GiB。具体获取方式可参考“查询可用资源规格“接口
  payload.item.import_config.packages
    array    数据包名列表
  payload.item.import_config.path
    string    数据包路径
  payload.item.import_config.priority
    integer    数据包处理任务优先级
  payload.item.import_config.type
    string    导入任务数据类型
  payload.item.import_progress
    string    导入任务进度
  payload.item.import_progress.failed_num
    integer    导入数据包失败数
  payload.item.import_progress.importing_num
    integer    正在导入数据包数量
  payload.item.import_progress.status
    string    导入任务状态
  payload.item.import_progress.success_num
    integer    导入数据包成功数
  payload.item.import_progress.total_num
    integer    导入数据包总数量
  payload.item.project_id
    string    项目id
  payload.item.source_type
    string    导入任务数据类型
  payload.item.update_at
    integer    导入任务更新时间，UTC标准时间毫秒时间戳
  payload.item.user_id
    string    用户id
  payload.item.user_name
    string    用户名
  payload.item.workspace_id
    string    工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": {
      "create_at": 0,
      "data_source": "string",
      "dcl_id": "string",
      "id": "string",
      "import_config": {
        "agreement_confirm": true,
        "desensitize_processor_config": {
          "envs": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "processor_id": 0,
          "resource_spec": "string"
        },
        "is_select_all_packages": true,
        "opendata_processor_config": {
          "envs": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "processor_id": 0,
          "resource_spec": "string"
        },
        "packages": [
          "string"
        ],
        "path": "string",
        "priority": 0,
        "type": "string"
      },
      "import_progress": {
        "failed_num": 0,
        "importing_num": 0,
        "status": "string",
        "success_num": 0,
        "total_num": 0
      },
      "project_id": "string",
      "source_type": "string",
      "update_at": 0,
      "user_id": "string",
      "user_name": "string",
      "workspace_id": "string"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
