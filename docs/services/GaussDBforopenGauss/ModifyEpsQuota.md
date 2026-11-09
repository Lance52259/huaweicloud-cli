# ModifyEpsQuota

修改企业项目配额。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/enterprise-projects/quotas`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --eps_quotas.[N].enterprise_projects_id
    required    string    body    企业项目Id。
  --eps_quotas.[N].instance_quota
    optional    integer    body    实例的配额。取值范围：实际创建的实例个数 ~ 100,000。
  --eps_quotas.[N].ram_quota
    optional    integer    body    内存的配额。单位GB。取值范围：实际使用的内存 ~ 2,147,483,646。
  --eps_quotas.[N].vcpus_quota
    optional    integer    body    cpu的配额。取值范围：实际使用的cpu核数 ~ 2,147,483,646。
  --eps_quotas.[N].volume_quota
    optional    integer    body    存储空间的配额。单位：GB。取值范围：实际使用的存储空间 ~ 2,147,483,646。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ModifyEpsQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ModifyEpsQuota --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "eps_quotas": [
      {
        "enterprise_projects_id": "",
        "instance_quota": 1000,
        "ram_quota": 200000,
        "vcpus_quota": 150000,
        "volume_quota": 200000
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ModifyEpsQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
