# ShowNotebook

获取notebook详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/notebooks/{{notebook_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --notebook_id
    required    string    path    notebook id
```

## 请求示例

```bash
hcloud eiHealth ShowNotebook/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --notebook_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    notebook ID
  name
    string    notebook名称
  eihealth_project_id
    string    **参数解释**：
    空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  eihealth_project_name
    string    **参数解释**：
    空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  description
    string    notebook描述
  creator
    string    notebook所属用户
  url
    string    notebook访问URL
  flavor.cpu_type
    string    **参数解释**：
    cpu架构类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * X86: X86架构
    * ARM：ARM架构
    **默认取值**：
    X86
  flavor.cpu
    number    notebook占用的cpu,0.1核为100m,单位为"C"
  flavor.gpu
    number    notebook占用的gpu，0.1为使用单卡10%，1为占满单个显卡，1+为使用多个显卡
  flavor.gpu_type
    string    **参数解释**：
    gpu架构类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * GPU：支持GPU
    * [Snt9：支持Snt9](tag:hws)
    **默认取值**：
    不涉及
  flavor.memory
    number    notebook占用的内存,单位为"G"
  status
    string    -
  image.image_type
    string    -
  image.image_info.source_project_name
    string    源项目名
  image.image_info.image_name
    string    镜像名
  image.image_info.image_tag
    string    镜像tag名
  image.image_info.profile
    string    -
  storages.[N].path
    string    notebook存储路径
  storages.[N].mount_path
    string    挂载路径，由于目前暂不支持自定义挂载，暂不开放
  create_time
    string    notebook创建时间
  update_time
    string    notebook更新时间
  failed_message
    string    notebook失败信息
  events.[N].type
    string    任务启动事件类型
  events.[N].count
    integer    任务启动事件发生次数
  events.[N].reason
    string    任务启动事件状态
  events.[N].message
    string    任务启动事件详细信息
  events.[N].first_timestamp
    string    任务启动事件首次上报时间
  events.[N].last_timestamp
    string    任务启动事件末次上报时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-09-10T10:07:17Z",
  "creator": "notebook_creator",
  "description": "notebook description in here",
  "failed_message": "failed massage in here",
  "flavor": {
    "cpu": "1",
    "gpu": "0",
    "memory": "100"
  },
  "id": "DE-7d558ef8-c73d-11ea-964c-0255ac100033",
  "image": {
    "image_info": {
      "image_name": "eihealth-notebook",
      "image_tag": "3.1.0-latest",
      "profile": "PY3",
      "source_project_name": "eihealth-project"
    },
    "image_type": "SYSTEM"
  },
  "name": "notebook-example",
  "status": "Running",
  "storages": [
    {
      "mount_path": "/example",
      "path": "project_name:/example"
    }
  ],
  "update_time": "2020-09-10T10:07:17Z",
  "url": "https://0.0.0.0:0000/0951eb641.../notebook/e4a3b97a.../services/notebook"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
