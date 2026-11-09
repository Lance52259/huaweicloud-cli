# BatchCreateDatapanelObjects

数据面批量创建数据类纳管的数据对象

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/datapanel/{{dataclass}}/data-objects/batch-create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dataclass
    required    string    path    数据类ID, 您可通过调用[查询数据类列表](ListDataclass.xml)接口获取数据类ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --data_object_list.[N]
    optional    array<object>    body    单个数据对象json体，键值根据对应数据类所需的字段添加
  --format_version
    optional    integer    body    对齐的模板版本号，默认传1
  --id
    optional    string    body    唯一标识ID
  --name
    optional    string    body    名称
  --trigger_flag
    optional    boolean    body    触发标志
  --type
    optional    string    body    描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster BatchCreateDatapanelObjects/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster BatchCreateDatapanelObjects/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_object_list": [
      {}
    ],
    "format_version": 1,
    "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "name": "MyDemo",
    "trigger_flag": true,
    "type": "this is a demo"
  },
  "path": {
    "dataclass": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster BatchCreateDatapanelObjects/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    唯一标识ID
  [N].event_id
    string    唯一事件标识ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "c17d411f-a0c0-4645-a90e-7f133aaee10c"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
