# ListPublishedApp

查询已发布的应用。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-groups/{{app_group_id}}/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_group_id
    required    string    path    应用组ID。
  --app_id
    optional    string    query    应用ID。
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --name
    optional    string    query    应用名称。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --state
    optional    string    query    应用状态：
    * `NORMAL` - 正常状态。
    * `FORBIDDEN` - 禁用状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListPublishedApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListPublishedApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "app_group_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "state": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListPublishedApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    应用ID。
  items.[N].name
    string    应用名称。
  items.[N].version
    string    应用版本号。
  items.[N].command_param
    string    启动命令行参数。
  items.[N].execute_path
    string    执行路径。
  items.[N].work_path
    string    应用工作目录。
  items.[N].icon_path
    string    应用图标的路径。
  items.[N].icon_index
    integer    应用图标的索引。
  items.[N].description
    string    应用描述。
  items.[N].app_group_id
    string    应用组标识Id。
  items.[N].state
    string    应用状态：
    * `NORMAL` - 正常状态。
    * `FORBIDDEN` - 禁用状态。
  items.[N].tenant_id
    string    所在的租户ID。
  items.[N].publish_at
    string    发布时间。
  items.[N].source_type
    integer    应用类型：
    - '1':系统内置应用
    - '2':镜像应用
    - '3':自定义应用
  items.[N].publisher
    string    应用发布者。
  items.[N].icon_url
    string    图标url。
  items.[N].publishable
    boolean    是否可发布应用：
    - true: 可发布。
    - false: 不可发布。
  items.[N].sandbox_enable
    boolean    是否使用沙箱模式运行，取值为：
    - false: 表示不以沙箱模式运行。
    - true: 表示以沙箱模式运行。
  items.[N].is_pre_boot
    boolean    是否开启应用预开，取值为：
    - false: 表示关闭应用预开。
    - true: 表示开启应用预开。
  items.[N].pre_launch_policy
    integer    预开状态：0：非预开，1：会话预开，3：应用预开。
  items.[N].app_extended_info.extended_info.{*}
    string    扩展信息的键值对映射
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "items": [
    {
      "app_group_id": "575772274859184144",
      "command_param": "yQhK1urkWx0XR8ILGdSeFvqJYyMHURzP",
      "description": "应用description256261241750805",
      "execute_path": "C:\\Program Files (x86)\\Google应用\\appH7wqKcwpfk\\app0256aVegjU\\chrome.exe",
      "icon_index": 1499,
      "icon_path": "C:\\Users\\zhangSan\\AppData\\Local应用\\Google\\appAXwSgdKA1FyDkbejBs2f.jpg",
      "icon_url": "",
      "id": "575772278315290631",
      "is_pre_boot": false,
      "name": "应用name2531691942",
      "publish_at": "2023-06-06T14:13:58.914Z",
      "publisher": "tPPgWwxy5T130lX",
      "sandbox_enable": false,
      "source_type": 2,
      "state": "NORMAL",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "version": "V1.9202534394",
      "work_path": "C:\\Users\\zhangssan\\AppData应用\\Local\\Google\\app5P521tF0RMkLrihaO0DR"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
