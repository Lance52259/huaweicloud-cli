# KeystoneCreateProject

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)创建项目。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3/projects`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project.name
    required    string    body    项目名称。必须以存在的"区域ID_"开头，长度小于等于64字符。例如区域“华北-北京一”的区域ID为“cn-north-1”，在其下创建项目时，项目名应填“cn-north-1_IAMProject”
  --project.parent_id
    required    string    body    区域对应的项目ID，例如区域“华北-北京一”区域对应的项目ID为：04dd42abe48026ad2fa3c01ad7fa.....，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --project.description
    optional    string    body    项目描述信息，长度小于等于255字符。
  --project.domain_id
    optional    string    body    项目所属账号ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM KeystoneCreateProject/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneCreateProject/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "project": {
      "description": "IAMDescription",
      "domain_id": "d1294857fdf64251994892b344f53e88",
      "name": "cn-north-1_IAMProject",
      "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM KeystoneCreateProject/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  project.is_domain
    boolean    false.
  project.description
    string    项目描述信息。
  project.links.self
    string    资源链接地址。
  project.enabled
    boolean    项目是否可用。
  project.id
    string    项目ID。
  project.parent_id
    string    如果查询自己创建的项目，则此处返回所属区域的项目ID。
    
    如果查询的是系统内置项目，如cn-north-4，则此处返回账号ID。
  project.domain_id
    string    项目所属账号ID。
  project.name
    string    项目名称。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "project": {
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "id": "07707ab14980265e2f5fc003a021bbc3",
    "is_domain": false,
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/projects/07707ab14980265e2f5fc003a021bbc3"
    },
    "name": "cn-north-1_IAMProject",
    "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
