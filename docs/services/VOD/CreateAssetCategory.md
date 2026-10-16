# CreateAssetCategory

创建媒资分类。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/category`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --name
    required    string    body    媒资分类名称，最大64字节。
  --parent_id
    optional    integer    body    父分类ID。
    
    若不填，则默认生成一级分类。
    
    根节点分类ID为0。
```

## 请求示例

```bash
hcloud VOD CreateAssetCategory --cli-profile=profileName --project_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    媒资分类名称。
  parent_id
    integer    父分类ID。
    一级分类父ID为0。
  id
    integer    媒资分类ID。
  level
    integer    媒资分类层级。
    
    取值如下：
    - 1：一级分类层级。
    - 2：二级分类层级。
    - 3：三级分类层级。
  projectId
    string    项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 334,
  "level": 1,
  "name": "电影",
  "parent_id": 0,
  "projectId": "58411d8df9064*****75d75b54e01358"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
