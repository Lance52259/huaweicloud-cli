# CreateWarehouseApp

在应用仓库中新增应用。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-warehouse/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_category
    required    string    body    应用分类：
    * `GAME` - 游戏
    * `BUSSINESS_INTELLIGENCE` - 商业智能
    * `SECURE_STORAGE` - 安全与存储
    * `MULTIMEDIA_AND_CODING` - 多媒体与编解码
    * `PROJECT_MANAGEMENT` - 项目管理
    * `PRODUCTIVITY_AND_COLLABORATION` - 生产力与协作
    * `WEB_ADN_APPLICATION` - 网页与应用开发
    * `GRAPHIC_DESIGN` - 图形设计
    * `OTHER` - 其它
  --app_name
    required    string    body    应用名称,名称需满足如下规则:
    1. 由中文，英文大小写，数字，_-组成。
    2. 长度范围1~64个字符。
  --appfile_store_path
    required    string    body    应用在obs桶的存储路径。
  --os_type
    required    string    body    系统类型，当前仅支持Windows。
    * `Linux` -
    * `Windows` -
    * `Other` -
  --version_id
    required    string    body    版本号,名称需满足如下规则:
    1. 由可见字符组成。
    2. 长度范围1~64个字符。
  --version_name
    required    string    body    版本描述,名称需满足如下规则:
    1. 由可见字符组成。
    2. 长度范围1~255个字符。
  --app_description
    optional    string    body    应用仓库中的应用描述。
  --app_extended_info.extended_info.{*}
    optional    string    body    扩展信息的键值对映射
  --app_file_size
    optional    integer    body    应用文件大小，单位为KB。
  --app_icon
    optional    string    body    > - 图片的默认大小当前限制为8KB，即1024 * 8字节。
    > - 如果数据格式为data;image/png;base64,iVBORw0KGgoAAAANS时实际大小约为字段约为：size * 4/3 + 4bytes。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp CreateWarehouseApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateWarehouseApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_category": "GAME",
    "app_description": "XXX公司 XX软件开发应用",
    "app_extended_info": {
      "extended_info": {
        "{*}": "value"
      }
    },
    "app_file_size": 366,
    "app_icon": "a2FybWEK",
    "app_name": "记事本",
    "appfile_store_path": "/28fdsuvj222/notepad++.exe",
    "os_type": "windows",
    "version_id": "3.1.2",
    "version_name": "测试版本"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp CreateWarehouseApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用的记录id。
  app_id
    string    应用id。
  tenant_id
    string    租户id。
  app_name
    string    应用名称。
  app_category
    string    应用分类：
    * `GAME` - 游戏
    * `BUSSINESS_INTELLIGENCE` - 商业智能
    * `SECURE_STORAGE` - 安全与存储
    * `MULTIMEDIA_AND_CODING` - 多媒体与编解码
    * `PROJECT_MANAGEMENT` - 项目管理
    * `PRODUCTIVITY_AND_COLLABORATION` - 生产力与协作
    * `WEB_ADN_APPLICATION` - 网页与应用开发
    * `GRAPHIC_DESIGN` - 图形设计
    * `OTHER` - 其它
  os_type
    string    系统类型，当前仅支持Windows。
    * `Linux` -
    * `Windows` -
    * `Other` -
  version_id
    string    版本号。
  version_name
    string    版本名称。
  appfile_store_path
    string    应用文件的存放路径。
  app_file_size
    string    应用文件的大小，以KB为单位。
  app_description
    string    应用描述。
  appicon_store_path
    string    应用文件的存放路径。
  create_time
    string    应用创建时间。
  modify_time
    string    应用修改时间。
  verify_time
    string    应用审核时间。
  verify_status
    string    审核状态：
    * `VERIFYING` - 审核中
    * `VERIFY_PASS` - 审核通过
    * `Verify_FAIL` - 审核不通过
  verify_comment
    string    审核的评论意见。
  app_icon
    string    app的图标文件。
  app_extended_info.extended_info.{*}
    string    扩展信息的键值对映射
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_category": "PRODUCTIVITY_AND_COLLABORATION",
  "app_description": "A postman setup exe.",
  "app_file_size": "401",
  "app_icon": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAIAAAACACAYAAADDP*************ABGdBTUEAALGPC/xhBQAAACBjSFJNAAB6JgAAgIQAAPoAAAC",
  "app_id": "694648268205850627",
  "app_name": "Postman",
  "appfile_store_path": "file/Postman.exe",
  "create_time": "2024-05-07T07:16:27.791729999Z",
  "id": "694648268272959491",
  "modify_time": "2024-05-07T07:16:27.791729999Z",
  "os_type": "Windows",
  "tenant_id": "26a0420e9e284569a23f1b2f7d9b5011",
  "verify_status": "VERIFYING",
  "version_id": "7.9.0.0",
  "version_name": "Canary"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
