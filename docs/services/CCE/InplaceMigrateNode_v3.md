# InplaceMigrateNode

该API用于在指定集群下腾挪节点到另一集群。

> 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/operation/in-place-migrateto/{{target_cluster_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --target_cluster_id
    required    string    path    **参数解释**：
    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodes.[N].uid
    required    string    body    **参数解释**：
    节点ID，节点ID获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --apiVersion
    optional    string    body    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  --kind
    optional    string    body    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    InPlaceMigrateNodesTask
  --spec.dataDiskCleanUpOption.enable
    optional    boolean    body    **参数解释：**
    该参数用于控制腾挪节点时，是否擦除节点的除系统盘外的数据盘。
    **约束限制：**
    不涉及
    **取值范围：**
    - false：腾挪节点时，不擦除节点的除系统盘外的数据盘。          
    - true：腾挪节点时，擦除节点的除系统盘外的数据盘。
    
    **默认取值：**
    false
  --spec.dataDiskCleanUpOption.onFailure
    optional    string    body    **参数解释：**
    该参数用于控制腾挪节点时，擦除节点的数据盘失败时的处理策略。
    **约束限制：**
    不涉及
    **取值范围：**
    - ignore：表示清理数据盘失败时忽略错误，继续执行。
    - abort：表示清理数据盘失败时立即停止，并向上报错。
    
    **默认取值：**
    ignore
  --spec.extendParam.alpha.cce/postInstall
    optional    string    body    **参数解释**：
    安装后执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.alpha.cce/preInstall
    optional    string    body    **参数解释**：
    安装前执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.waitPostInstallFinish
    optional    boolean    body    **参数解释：**
    该参数用于控制腾挪节点时， **post-install脚本执行完成前允许节点调度** 的行为。当该参数未设置或者为false时，在kubernetes节点就绪时，容器即可被调度到可用节点。当该参数为true时，在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    **约束限制：**
    不涉及
    **取值范围：**
    - false：在kubernetes节点就绪时，容器即可被调度到可用节点。          
    - true：在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **默认取值：**
    false
  --status.jobID
    optional    string    body    **参数解释**：
    任务ID，供调用者查询任务进度。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE InplaceMigrateNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE InplaceMigrateNode/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "spec": {
      "dataDiskCleanUpOption": {
        "enable": true,
        "onFailure": "string"
      },
      "extendParam": {
        "alpha": {
          "cce/postInstall": "string",
          "cce/preInstall": "string"
        },
        "waitPostInstallFinish": true
      },
      "nodes": [
        {
          "uid": "string"
        }
      ]
    },
    "status": {
      "jobID": "string"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "target_cluster_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE InplaceMigrateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  kind
    string    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    InPlaceMigrateNodesTask
  spec.nodes.[N].uid
    string    **参数解释**：
    节点ID，节点ID获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.dataDiskCleanUpOption.enable
    boolean    **参数解释：**
    该参数用于控制腾挪节点时，是否擦除节点的除系统盘外的数据盘。
    **约束限制：**
    不涉及
    **取值范围：**
    - false：腾挪节点时，不擦除节点的除系统盘外的数据盘。          
    - true：腾挪节点时，擦除节点的除系统盘外的数据盘。
    
    **默认取值：**
    false
  spec.dataDiskCleanUpOption.onFailure
    string    **参数解释：**
    该参数用于控制腾挪节点时，擦除节点的数据盘失败时的处理策略。
    **约束限制：**
    不涉及
    **取值范围：**
    - ignore：表示清理数据盘失败时忽略错误，继续执行。
    - abort：表示清理数据盘失败时立即停止，并向上报错。
    
    **默认取值：**
    ignore
  spec.extendParam.alpha.cce/preInstall
    string    **参数解释**：
    安装前执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.alpha.cce/postInstall
    string    **参数解释**：
    安装后执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.waitPostInstallFinish
    boolean    **参数解释：**
    该参数用于控制腾挪节点时， **post-install脚本执行完成前允许节点调度** 的行为。当该参数未设置或者为false时，在kubernetes节点就绪时，容器即可被调度到可用节点。当该参数为true时，在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    **约束限制：**
    不涉及
    **取值范围：**
    - false：在kubernetes节点就绪时，容器即可被调度到可用节点。          
    - true：在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **默认取值：**
    false
  status.jobID
    string    **参数解释**：
    任务ID，供调用者查询任务进度。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "InPlaceMigrateNodesTask",
  "spec": {
    "dataDiskCleanUpOption": {
      "enable": true,
      "onFailure": "ignore"
    },
    "extendParam": {},
    "nodes": [
      {
        "uid": "d30a28c2-8402-11f1-be5d-0255ac1000f3"
      }
    ]
  },
  "status": {
    "jobID": "3f01b88d-8403-11f1-be5d-0255ac1000f3"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
