# BSSINTL (BSSINTL) Error Codes

This file is the model error code table for all operations of the service BSSINTL. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CBC.0000 |  | Succeeded. | The interface is invoked successfully. |
| CBC.0999 |  | Other errors. | Submit a trouble ticket or contact customer service. |
| CBC.0100 |  | Invalid parameter. | Check the input parameters. |
| CBC.0101 |  | Invalid parameter. | Check the input parameters. |
| CBC.0150 |  | Invalid operation. | Try again or contact customer service. |
| CBC.0151 |  | Access denied. | Check the authentication information. |
| CBC.0154 |  | Invalid or expired token. | Check the authentication information. |
| CBC.0155 |  | The request was a valid request, but the server is refusing to respond to it. | Try again or contact customer service. |
| CBC.0250 |  | Connection request control triggered. | Please try again later. |
| CBC.30000010 |  | Operation not allowed because the order is invalid or does not exist. | Check the order status or contact customer service. |
| CBC.30010035 |  | resource deleted. | Verify the resource status or select another resource operation. |
| CBC.30010036 |  | Renewal is only supported for primary resources. | Select a primary resource to renew or select another resource to be renewed. |
| CBC.3002 |  | The resource has been locked. | Verify the resource status or select another resource operation. |
| CBC.30050006 |  | Automatic order payment failed. | Manually pay or contact customer service. |
| CBC.3006 |  | The cloud service type is not supported. | Check the cloud service type or select another cloud service type. |
| CBC.3016 |  | Expired resources exist. | Verify the resource status or select another resource operation. |
| CBC.3106 |  | The order status has changed and no payment can be made. | Check the order status. |
| CBC.3112 |  | The coupon or stored-value card has been used. | Check the usage of coupons or stored value cards. |
| CBC.3124 |  | Resources have been unsubscribed from. | Verify the resource status or select another resource operation. |
| CBC.3144 |  | Operation not supported. There is an order in progress for this resource. | Verify the resource status or select another resource operation. |
| CBC.3128 |  | The resource does not have renewed periods or its renewed periods have taken effect, and the renewal periods cannot be unsubscribed from. | Verify the resource status or select another resource operation. |
| CBC.3141 |  | Cloud service quota or capacity is insufficient, or the resource specifications have changed. | Check the cloud service quota or capacity usage and the cloud service specification change. |
| CBC.3155 |  | Insufficient enterprise project fund quota, or invalid project. | Check the enterprise project status and project fund quota usage. |
| CBC.3162 |  | The add-on package you purchased does not meet payment requirements. | Please check the payment conditions of the purchased fuel bag. |
| CBC.3185 |  | The cloud service can only be unsubscribed from as a whole. | Check the type of the unsubscribed resource. |
| CBC.3638 |  | Subscription to bandwidth add-on packages cannot be renewed. | Check the renewal resource type. |
| CBC.3640 |  | Bandwidth add-on packages cannot be unsubscribed from. | Check the type of the unsubscribed resource. |
| CBC.4001 |  | The template does not exist. | Check the template status or contact customer service. |
| CBC.4002 |  | Failed to generate the verification code. | Try again or contact customer service. |
| CBC.4003 |  | The verification code is successfully generated but fails to be sent. | Try again or contact customer service. |
| CBC.4004 |  | The email address is empty. | Check the email address format and enter a correct email address format. |
| CBC.4005 |  | The mobile number is empty. | Check whether the mobile number is correct. |
| CBC.4006 |  | Failed to verify the mobile number. | Check whether the mobile number is correct. |
| CBC.4007 |  | Failed to verify the email address. | Check whether the entered email address is correct. |
| CBC.4008 |  | Invalid verification code. | Check the verification code status or try again. |
| CBC.4009 |  | The verification code is available, but the number of verification failures is greater than 3. | Check the verification code status or try again. |
| CBC.4015 |  | The number of verification code sending times has reached the upper limit. | Try again later or contact customer service. |
| CBC.5001 |  | You are not a partner yet. | The account is not a partner. Please change the account or apply to become a Huawei partner user. |
| CBC.50010059 |  | Customer association not supported for distributors. | Customer association not supported for distributors. |
| CBC.50010085 |  | Customer association not allowed. The account of this partner has been restricted. | Customer association not allowed. The account of this partner has been restricted. |
| CBC.50010086 |  | Customer association not allowed. This partner is a Huawei Cloud reseller, and the account of its associated distributor has been restricted. | Customer association not allowed. This partner is a Huawei Cloud reseller, and the account of its associated distributor has been restricted. |
| CBC.5002 |  | The customer does not exist. | Your account has been associated with a partner account. Please cancel the association before performing this operation. |
| CBC.5003 |  | Insufficient balance. | The available credit balance is insufficient. Recharge the BP account and try again.\nThe customer's balance is insufficient. Recharge the account or contact the partner to allocate funds. |
| CBC.5004 |  | You do not have the operation permission to the customer. | If the account is not a BP user, change the account or apply for association as a BP sub-user. |
| CBC.5005 |  | The customer is being authenticated by HUAWEI CLOUD. | Real-name authentication is in progress. Do not submit it again. |
| CBC.5006 |  | The customer type (individual/enterprise) is different from the customer type stored in HUAWEI CLOUD. | An error occurs during real-name authentication. The user type may be incorrect. |
| CBC.5007 |  | The subscribed products must belong to the same region. | The subscribed products must belong to the same region. |
| CBC.5012 |  | The account name already exists. | The account already exists. |
| CBC.5013 |  | The email address already exists.  | Enter another email address. |
| CBC.5014 |  | The mobile number already exists. | The user's mobile number already exists. |
| CBC.5015 |  | Invalid account name. | The account format is incorrect. Enter a correct account as prompted. |
| CBC.5016 |  | Invalid email address. | Check whether the email address format is valid and enter another one. |
| CBC.5017 |  | Invalid mobile number. | The format of the mobile number is incorrect. Enter the mobile number as prompted. |
| CBC.5018 |  | Duplicate xAccountId. | Duplicate sub-customer ID. Generate another sub-customer ID (machine-machine interface). |
| CBC.5019 |  | The number of customers exceeds the license limit. | The number of tenants exceeds the license limit. Apply for more domains. |
| CBC.5020 |  | Partial failure. | Partial failure (machine-machine interface) |
| CBC.5023 |  | The account type does not match the association type.  | Check whether the account type matches the partner association type. |
| CBC.5024 |  | This API cannot be invoked because the association type of the customer is incorrect. | Check the customer association type or perform the operation with another customer. |
| CBC.5025 |  | An exception occurred when the customer authorized rights to the partner. | Try again later or contact customer service. |
| CBC.5041 |  | Resources in this order have been unsubscribed. | Check the resource status in the order. |
| CBC.6001 |  | Required param resource id or riInstanceId is null or empty. | Check the resource id or riInstanceId. |
| CBC.6006 |  | The required product cannot be found. | Check whether the product to be queried exists or contact customer service. |
| CBC.7001 |  | Failed to allocate money to the member account because the primary account is not associated with the sub-account. | Check whether the enterprise master account is associated with member accounts. |
| CBC.7004 |  | The initiated service operation does not meet the service check item requirement.  | Check whether the operation meets the service check items or contact customer service. |
| CBC.70600026 |  | Huawei Cloud cannot review the information you submitted for real-name authentication. Contact your account manager. | Huawei Cloud cannot review the information you submitted for real-name authentication. Contact your account manager. |
| CBC.7181 |  | The credit limit allocated to or withdrawn from the customer account has expired. | Check the validity period of the credit limit. |
| CBC.7151 |  | Expired verification code. | Check the verification code status. |
| CBC.7152 |  | Incorrect verification code. | Verify that the verification code is correct. |
| CBC.7188 |  | The customer has passed real-name authentication or is being reviewed. | Check the customer's real-name authentication. |
| CBC.7189 |  | The number of users who used the certificate ID for real-name authentication has reached the maximum limit. | Check the real-name authentication usage of the certificate number or contact customer service. |
| CBC.7191 |  | The number of real-name authentication times of the customer exceeds the upper limit. | Check the maximum number of real-name authentication attempts or contact customer service. |
| CBC.7193 |  | The certificate ID is from an invalid certificate and cannot be used for real-name authentication. | Check the ID number status or contact customer service. |
| CBC.7202 |  | Real-name authentication failed. | Try again or contact customer service. |
| CBC.7219 |  | Real-name authentication information does not match the facial image. | Try again or contact customer service. |
| CBC.7228 |  | Invalid password. | Check the password format or contact customer service. |
| CBC.7253 |  | The picture of the ID card is invalid or blurred. | Check the photo status or upload the photo again. |
| CBC.7254 |  | Currently, registration with HUAWEI CLOUD is not available to users in this country. | Try another registration country or contact customer service. |
| CBC.7255 |  | The ID information or mobile number is incorrect. | Check the cardholder's identity and mobile number. |
| CBC.7256 |  | The legal entity information is incorrect. | Check the legal entity information or contact customer service. |
| CBC.7257 |  | The enterprise information is incorrect. | Check whether the enterprise information is correct. |
| CBC.7265 |  | You are a partner and cannot be authenticated as an individual using your real name. | Use personal identification information for real-name authentication. |
| CBC.7267 |  | The member account is being associated with a master account and cannot perform real-name authentication again. | Check the association status of the enterprise member account and use another enterprise member account for real-name authentication or contact customer service. |
| CBC.7281 |  | Your account has been frozen because your consumption has exceeded the budget set by your partner. Therefore, your resource subscription cannot be renewed. | Apply to the partner for unfreezing or contact customer service. |
| CBC.99000000 |  | You do not have the operation permission to the customer. | Check the relationship between the partner and the customer. |
| CBC.99000004 |  | An exception occurred when the customer authorized rights to the partner. | Try again later or contact customer service. |
| CBC.99000026 |  | Incorrect verification code. | Verify that the verification code is correct. |
| CBC.99000027 |  | Expired verification code. | Check the verification code status. |
| CBC.99000028 |  | The email address already exists. | Please try entering another email address. |
| CBC.99000031 |  | Invalid DomainName. | Check whether domainName is valid. |
| CBC.99000032 |  | Invalid email address. | Please try entering another email address. |
| CBC.99000034 |  | Currently, registration with HUAWEI CLOUD is not available to users in this country. | Currently, customers in this country cannot register with HUAWEI CLOUD. |
| CBC.99000035 |  | This customer has not been associated with you. | Check the association between the partner and the sub-customer. |
| CBC.99000036 |  | Invalid password. | Check whether the password format is correct. |
| CBC.99000037 |  | You do not have the permission to operate this Huawei Cloud reseller. | Check the relationship between the partner and this  Huawei Cloud reseller. |
| CBC.99000038 |  | The account name already exists. | Check whether the customer login name already exists. |
| CBC.99000046 |  | Insufficient budget. | Please check the budget. |
| CBC.99000049 |  | The customer associated in Reseller model has no account balance. | The resale sub-customer has no account balance. |
| CBC.99000050 |  | Query for the result of associating partner and its sub-customer timed out. Use the API for querying customers to check the association result. | Query the customer list to confirm the final association result. |
| CBC.99000051 |  | Customer creation failed because this mobile number or email address has been pre-registered by Huawei. | Please register with the partner platform and try again. |
| CBC.99003004 |  | The resource has dependencies. | Check the resource status and dependency. |
| CBC.99003012 |  | The resource ID does not exist. | Check the resource status. |
| CBC.99003016 |  | The resources have expired and been deleted or do not exist. | Check the resource status. |
| CBC.99003100 |  | This operation is not allowed because some resources are included in your orders to be paid. | Check the status of the order associated with the resource. |
| CBC.99003106 |  | The order status has changed and no payment can be made. | Check the order status. |
| CBC.99003108 |  | Unavailable discount. | Check whether the discount is available. |
| CBC.99003110 |  | The order has not been paid before the expiration time. Please re-submit the order. | Please resubmit the order. |
| CBC.99003112 |  | The coupon or stored-value card has been used. | Check the usage of coupons or stored value cards. |
| CBC.99003115 |  | An error occurred. Try again later. | Please try again later. |
| CBC.99003116 |  | The restriction to selected coupon regulates that the coupon cannot be used with the discount at the same time. | The selected coupon limit cannot be used together with the discount. |
| CBC.99003117 |  | The selected discount is less than the minimum discount rate configured for the selected coupon. | The selected coupon is configured with a minimum discount rate, but the selected discount rate is smaller than the discount rate. Please select another one. |
| CBC.99003124 |  | Resources have been unsubscribed from. | Check the resource status. |
| CBC.99003128 |  | The resource does not have renewed periods or its renewed periods have taken effect, and the renewal periods cannot be unsubscribed from. | Check the resource renewal period. |
| CBC.99003141 |  | Cloud service quota or capacity is insufficient, or the resource specifications have changed. | Check the cloud service quota or capacity usage and the cloud service specification change. |
| CBC.99003144 |  | Operation not supported. There is an order in progress for this resource. | Check the resource status. |
| CBC.99003151 |  | This discount cannot be used together with other discounts. | The discount you have selected cannot be used with other discounts. |
| CBC.99003155 |  | Insufficient enterprise project fund quota, or invalid project. | Check the enterprise project status and project fund quota usage. |
| CBC.99003156 |  | Coupons applicable to Marketplace products cannot be used together with dedicated coupons. | Please try again later. |
| CBC.99003162 |  | The payment time must be earlier than the specified effective time. | Please check the payment conditions of the purchased fuel bag. |
| CBC.99003185 |  | The cloud service can only be unsubscribed from as a whole. | Check the type of the unsubscribed resource. |
| CBC.99003602 |  | Automatic renewal is not supported for expired or frozen resources. | Please confirm the renewal resource again. |
| CBC.99003605 |  | The billing mode of this product type cannot be converted into pay-per-use. | Please try again later. |
| CBC.99003609 |  | The billing mode of resources in the grace or retention period cannot be converted into pay-per-use. | Check the product type. |
| CBC.99003610 |  | The billing mode of pay-per-usage packages cannot be converted into pay-per-use. | Resources in the retention period cannot be converted to pay-per-use resources. |
| CBC.99003611 |  | The billing mode of solutions cannot be converted into pay-per-use. | The pay-per-usage package cannot be set to on-demand. |
| CBC.99003622 |  | Cannot be converted into the pay-per-use billing mode because there are transactions being processed. | Solution products cannot be changed to on-demand. |
| CBC.99003623 |  | Cannot be converted into the pay-per-use billing mode because the resource has been frozen due to security reasons. | Other transactions that are being processed cannot be transferred to pay-per-use. |
| CBC.99003624 |  | Cannot be converted into the pay-per-use billing mode because this account has been frozen. | Non-compliant frozen resources cannot be changed to on-demand. |
| CBC.99003626 |  | Resources in discount packages must be renewed as a whole and cannot be renewed together with other resources. | The account has been frozen and cannot be changed to on-demand. |
| CBC.99003634 |  | Subscription to bandwidth add-on packages cannot be renewed. | The resources that participate in the preferential package activity must be renewed as a whole and cannot be renewed together with other resources. |
| CBC.99003645 |  | Unsubscription not supported for the service type of the resource. | Unsubscription not supported for the service type of the resource. |
| CBC.99003638 |  | Bandwidth add-on packages cannot be unsubscribed from. | Bandwidth refueling package resources cannot be renewed. |
| CBC.99003652 |  | The template does not exist. | The soft cloud package cannot be unsubscribed from. |
| CBC.99004001 |  | Failed to generate the verification code. | Check the template status or contact customer service. |
| CBC.99004002 |  | The verification code is successfully generated but fails to be sent. | Try again later or contact customer service. |
| CBC.99004003 |  | Empty email address./Invalid format. | Try again or contact customer service. |
| CBC.99004004 |  | Empty mobile number./Invalid format. | Check whether the email address is empty or in a valid format. |
| CBC.99004005 |  | Failed to verify the email address. | Check whether the entered mobile number is empty or in a valid format. |
| CBC.99004007 |  | Invalid verification code. | Enter another email address or try again later. |
| CBC.99004008 |  | The verification code is available, but the number of verification failures is greater than 3. | Check the verification code status. |
| CBC.99004009 |  | The verification code entered is incorrect. | Check the verification code status. |
| CBC.99004010 |  | The number of verification code sending times has reached the upper limit (15 times per hour, 60 times per day). | Verify that the verification code is correct. |
| CBC.99004015 |  | Orders in this state cannot be canceled. | Try again later or contact customer service. |
| CBC.99005010 |  | The customer does not support payment via interface. | Check the order status. |
| CBC.99005036 |  | This API cannot be invoked because the association type of the customer is incorrect. | Contact customer service or use other payment methods. |
| CBC.99005024 |  | The order is not a degrade or unsubscription order. | Try to invoke the interface again for other types of customers. |
| CBC.99005026 |  | The partner did not complete real-name authentication or bucket authentication. | Check the order status or use another order. |
| CBC.99005030 |  | This API cannot be used by a sandbox account. | Check whether the real-name authentication attachment upload function is enabled for the partner or contact customer service. |
| CBC.99005035 |  | The resource cannot be found or unsubscribed from. | The test partner account cannot use this interface. Change the account and try again. |
| CBC.99006006 |  | The queried amount exceeds the upper limit. | Check the product status or contact customer service. |
| CBC.99006055 |  | The billing item does not exist. | The price inquiry result exceeds the upper limit. Change another product or specification and try again. |
| CBC.99006074 |  | The initiated service operation does not meet the service check item requirement.  | Check whether the charging factor exists. |
| CBC.99007004 |  | Real-name authentication failed. | Check whether the operation meets the service check items or contact customer service. |
| CBC.99007188 |  | The number of users who used the certificate ID for real-name authentication has reached the maximum limit. | Try again or contact customer service. |
| CBC.99007189 |  | The number of real-name authentication times of the customer exceeds the upper limit. | Check the real-name authentication usage of the certificate number or contact customer service. |
| CBC.99007191 |  | The certificate ID is from an invalid certificate and cannot be used for real-name authentication. | Check the maximum number of real-name authentication attempts or contact customer service. |
| CBC.99007193 |  | The ID information or mobile number is incorrect. | Check the ID number status or contact customer service. |
| CBC.99007253 |  | The legal entity information is incorrect. | Check the photo status or upload the photo again. |
| CBC.99007256 |  | The enterprise information is incorrect. | Check the legal entity information or contact customer service. |
| CBC.99007257 |  | You are a partner and cannot be authenticated as an individual using your real name. | Check whether the enterprise information is correct. |
| CBC.99007265 |  | The member account is being associated with a master account and cannot perform real-name authentication again. | Use personal identification information for real-name authentication. |
| CBC.99007267 |  | Re-authentication is not allowed because the enterprise member account is being invited to associate. | Check the association status of the enterprise member account and use another enterprise member account for real-name authentication or contact customer service. |
| CBC.99006093 |  | Failed to obtain tax rate information. | Please try again later. |
| CBC.18000014 |  | Inactive Cost Management | Please active Cost Management |
| CBC.6055 |  | Calculate result exceeds max value. | Please change the query parameters and try again |
| CBC.99000039 |  | xAccountId exists. | Please change xaccountId |
| CBC.99003649 |  | Unsubscription not supported for cloud services in trial use. | Unsubscription not supported for cloud services in trial use. |
| CBC.99003656 |  | Unsubscription not supported for resources frozen due to security reasons. | Unsubscription not supported for resources frozen due to security reasons. |
| CBC.99003198 |  | Insufficient organization budget. | Insufficient organization budget. |
| CBC.99003631 |  | Unsubscribed, deleted, and released resources cannot be renewed. | Unsubscribed, deleted, and released resources cannot be renewed. |
| CBC.99003654 |  | This renewal period cannot be canceled because it includes an add-on bandwidth package. | This renewal period cannot be canceled because it includes an add-on bandwidth package. |
| CBC.30000052 |  | The resource or account has been already frozen. |  |
| CBC.99003147 |  | Discounts and cash coupons cannot be used together. |  |
| CBC.50000036 |  | Credit limit adjustment for customers is not allowed because the partner is now in the credit control state. |  |
| CBC.99006073 |  | Project not found. |  |
| CBC.99008040 |  | Too many attempts. |  |
| CBC.99006066 |  | An error occurred during the query of the fee information. |  |
| CBC.99003650 |  | Unsubscription not supported for this cloud service from the KooGallery. |  |
| CBC.99006016 |  | Failed to query coupon information. |  |
| CBC.99006017 |  | Failed to query customer details. |  |
| CBC.99006024 |  | Failed to query product information. |  |
| CBC.99006050 |  | Incorrect usage measurement unit. |  |
| CBC.30050007 |  | It is not a primary resource, and the renewal quotation is not allowed. |  |
| CBC.30050008 |  | The period type or number of periods for the resource does not exist. |  |
| CBC.30050009 |  | The resources do not exist or has been deleted due to expiration. |  |
| CBC.30050010 |  | This operation is not allowed because some resources are included in the unpaid orders. |  |
| CBC.30050011 |  | The resources are being unsubscribed from or changed. |  |
| CBC.30050012 |  | Duplicate resource ID. |  |
| CBC.30050013 |  | The product cannot be renewed. |  |
| CBC.99003643 |  | Unsubscription not allowed for cloud services that have been invoiced. | Unsubscription not allowed for cloud services that have been invoiced. |
| CBC.99003651 |  | Unsubscription not supported. An operation associated with this instance is in progress. | Unsubscription not supported. An operation associated with this instance is in progress. |
| CBC.99003154 |  | The sum of the existing and renewal durations has exceeded the maximum. Select another renewal duration. | The sum of the existing and renewal durations has exceeded the maximum. Select another renewal duration. |
| CBC.99000092 |  | Incorrect subscription period. | Incorrect subscription period. |
| CBC.50000030 |  | Setting budgets not supported. This reseller's budget quota is insufficient. | Setting budgets not supported. This reseller's budget quota is insufficient. |
| CBC.50000033 |  | Budget setting permissions have been revoked. This reseller cannot set budgets. | Budget setting permissions have been revoked. This reseller cannot set budgets. |
| CBC.18000016 |  | Insufficient permissions. Contact your associated partner. | Insufficient permissions. Contact your associated partner. |
| CBC.99003647 |  | 该按需套餐包不支持退订。 | CBC.99003647 |
| CBC.99000089 |  | The current operation can only be performed on combined orders. | The current operation can only be performed on combined orders. |
| CBC.50010120 |  | Customer development not supported. There are no credits granted for the partner. | Customer development not supported. There are no credits granted for the partner. |
| CBC.18000048 |  | Too many independent accounting members. Specify a member account for query. | Too many independent accounting members. Specify a member account for query. |
| CBC.30010069 |  | The renewal period does not exist. | The renewal period does not exist. |
| CBC.99005003 |  | The balance is insufficient. | The available credit balance is insufficient. Recharge the BP account and try again.\nThe customer's balance is insufficient. Recharge the account or contact the partner to allocate funds. |
| CBC.30000067 |  | Unsubscription not supported. This resource has been deleted or the subscription to this resource has not been synchronized to CBC. | Unsubscription not supported. This resource has been deleted or the subscription to this resource has not been synchronized to CBC. |
| CBC.18000053 |  | Insufficient permissions. Contact your enterprise master. | Insufficient permissions. Contact your enterprise master. |
| CBC.50000053 |  | Unfreezing customer account failed. Selected object and the frozen object do not match. | Unfreezing customer account failed. Selected object and the frozen object do not match. |
| CBC.0156 |  | Access denied. The customer does not belong to the website you are now at. | Access denied. The customer does not belong to the website you are now at. |
| CBC.99000099 |  | The certificate attachment the customer submitted for real-name authentication exceeded the maximum size allowed. | The certificate attachment the customer submitted for real-name authentication exceeded the maximum size allowed. |
| CBC.99000100 |  | Incorrect format of the certificate attachment the customer submitted for real-name authentication. | Incorrect format of the certificate attachment the customer submitted for real-name authentication. |
| CBC.99008056 |  | The maximum number of transactions allowed today has been reached. | The maximum number of transactions allowed today has been reached. |
| CBC.30000053 |  | Unsubscription not supported. The billing mode of the resource is Savings Plans. | Unsubscription not supported. The billing mode of the resource is Savings Plans. |
| CBC.70600032 |  | The operation has failed due to abnormal identity information, which could result in non-compliance risks. If you have any questions, please submit a service ticket to the customer service. | The operation has failed due to abnormal identity information, which could result in non-compliance risks. If you have any questions, please submit a service ticket to the customer service. |
| CBC.99003143 |  | The product in this order is no longer available. | The product in this order is no longer available. |
| CBC.99003139 |  | Specifications of expired or frozen resources cannot be changed. Please renew the resources and try again. | Specifications of expired or frozen resources cannot be changed. Please renew the resources and try again. |
| CBC.99000062 |  | Cannot create multiple at the same time | Cannot create multiple at the same time |
| CBC.30010097 |  | Unsupported renewal period for this product. | Unsupported renewal period for this product. |
| CBC.30010094 |  | Unsubscription not supported for this product. | Unsubscription not supported for this product. |
| CBC.30010096 |  | Orders of dedicated zone or Cloud Alliance cannot be directly operated at this site. | Orders of dedicated zone or Cloud Alliance cannot be directly operated at this site. |

