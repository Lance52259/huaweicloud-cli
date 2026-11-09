# PublishApp

批量发布应用，不允许发布同名的应用。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-groups/{{app_group_id}}/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_group_id
    required    string    path    应用组ID。
  --items.[N].execute_path
    required    string    body    执行路径。
  --items.[N].name
    required    string    body    应用名称,名称需满足如下规则:
    1. 名称允许可见字符或空格，不可为全空格。
    2. 不允许包含如下字符:^;|~`{}[]<>。
    3. 长度1~64个字符。
  --items.[N].source_type
    required    integer    body    应用类型：
    - '1':系统保留不可用。
    - '2':镜像应用。
    - '3':自定义应用。
  --items.[N].app_extended_info.extended_info.{*}
    optional    string    body    扩展信息的键值对映射
  --items.[N].command_param
    optional    string    body    启动命令行参数。
  --items.[N].description
    optional    string    body    应用描述。
  --items.[N].icon_index
    optional    integer    body    应用图标的索引。
  --items.[N].icon_path
    optional    string    body    应用图标的路径。
  --items.[N].icon_uri
    optional    string    body    图标地址，该字段当前未使用。
    > - 图片的默认大小当前限制为8KB，即1024 * 8字节。
    > - 如果数据格式为data;image/png;base64,iVBORw0KGgoAAAANS时实际大小约为字段约为：size * 4/3 + 4bytes。
  --items.[N].is_pre_boot
    optional    boolean    body    是否开启会话预开。
  --items.[N].pre_launch_policy
    optional    integer    body    预开状态：0：非预开，1：会话预开，3：应用预开。
  --items.[N].publisher
    optional    string    body    应用发布者。
  --items.[N].sandbox_enable
    optional    boolean    body    是否使用沙箱模式运行，取值为：
    - false: 表示不以沙箱模式运行。
    - true: 表示以沙箱模式运行。
  --items.[N].source_image_ids.[N]
    optional    array<string>    body    镜像ids,最多20个。
  --items.[N].version
    optional    string    body    应用版本号。
  --items.[N].work_path
    optional    string    body    应用工作目录。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp PublishApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp PublishApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "items": [
      {
        "app_extended_info": {
          "extended_info": {
            "{*}": "value"
          }
        },
        "command_param": "",
        "description": "Google浏览器",
        "execute_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
        "icon_index": 1,
        "icon_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
        "icon_uri": "https://localhost/workspace/apss/a31adf13df14fsdf1.png",
        "is_pre_boot": true,
        "name": "Chrome",
        "pre_launch_policy": 0,
        "publisher": "Google Chrome",
        "sandbox_enable": false,
        "source_image_ids": [
          {}
        ],
        "source_type": 2,
        "version": "99.0.4844.51",
        "work_path": "C:\\Program Files\\7-Zip"
      }
    ]
  },
  "path": {
    "app_group_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp PublishApp --cli-profile=profileName --cli-jsonInput=request.json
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
      "app_group_id": "656582710889807872",
      "command_param": "",
      "description": "",
      "execute_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
      "icon_index": 0,
      "icon_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
      "id": "656599335839993860",
      "name": "7-Zip File Manager",
      "publish_at": "2024-01-15T08:39:56.265Z",
      "publisher": "Igor Pavlov",
      "sandbox_enable": false,
      "source_type": 2,
      "state": "NORMAL",
      "tenant_id": "26a0420e9e284569a23f1b2f7d9b5011",
      "version": "19.0.0.0",
      "work_path": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
