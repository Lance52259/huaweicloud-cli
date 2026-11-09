# UpdateWarehouseApp

修改应用仓库中的指定应用信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/app-warehouse/apps/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    应用仓库中的应用记录ID。
  --app_category
    optional    string    body    应用分类：
    * `GAME` - 游戏
    * `BUSSINESS_INTELLIGENCE` - 商业智能
    * `SECURE_STORAGE` - 安全与存储
    * `MULTIMEDIA_AND_CODING` - 多媒体与编解码
    * `PROJECT_MANAGEMENT` - 项目管理
    * `PRODUCTIVITY_AND_COLLABORATION` - 生产力与协作
    * `WEB_ADN_APPLICATION` - 网页与应用开发
    * `GRAPHIC_DESIGN` - 图形设计
    * `OTHER` - 其它
  --app_description
    optional    string    body    应用仓库中的应用描述。
  --app_extended_info.extended_info.{*}
    optional    string    body    扩展信息的键值对映射
  --app_icon
    optional    string    body    > - 图片的默认大小当前限制为8KB，即1024 * 8字节。
    > - 如果数据格式为data;image/png;base64,iVBORw0KGgoAAAANS时实际大小约为字段约为：size * 4/3 + 4bytes。
  --app_name
    optional    string    body    应用名称,名称需满足如下规则:
    1. 由中文，英文大小写，数字，_-组成。
    2. 长度范围1~64个字符。
  --os_type
    optional    string    body    系统类型，当前仅支持Windows。
    * `Linux` -
    * `Windows` -
    * `Other` -
  --version_id
    optional    string    body    版本号,名称需满足如下规则:
    1. 由可见字符组成。
    2. 长度范围1~64个字符。
  --version_name
    optional    string    body    版本描述,名称需满足如下规则:
    1. 由可见字符组成。
    2. 长度范围1~255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp UpdateWarehouseApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UpdateWarehouseApp --skeleton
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
    "app_icon": "a2FybWEK",
    "app_name": "记事本",
    "os_type": "windows",
    "version_id": "3.1.2",
    "version_name": "测试版本"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp UpdateWarehouseApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
