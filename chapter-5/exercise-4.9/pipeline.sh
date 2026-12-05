#!/usr/bin/env bash
set -euo pipefail

: "${PROJECT_ID:?PROJECT_ID is required}"
: "${PROJECT_NUMBER:?PROJECT_NUMBER is required}"
: "${REGISTRY:?REGISTRY is required}"
: "${REPOSITORY:?REPOSITORY is required}"
: "${GITHUB_SHA:?GITHUB_SHA is required}"

exercise_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
app_image_tag="$REGISTRY/$PROJECT_ID/$REPOSITORY/todo-app:$GITHUB_SHA"
server_image_tag="$REGISTRY/$PROJECT_ID/$REPOSITORY/todo-server:$GITHUB_SHA"
broadcaster_image_tag="$REGISTRY/$PROJECT_ID/$REPOSITORY/broadcaster:$GITHUB_SHA"
storage_bucket="dwk-gke-storage"
storage_ksa="dwk-storage-sa"
app_deployment="todo-app-dep"
server_deployment="todo-app-server-dep"
namespace=${DEPLOY_ENV:-stage}

echo "Building and publishing images for $exercise_dir"
docker build --platform linux/amd64 --tag "$app_image_tag" "$exercise_dir/todo-app"
docker build --platform linux/amd64 --tag "$server_image_tag" "$exercise_dir/todo-server"
docker build --platform linux/amd64 --tag "$broadcaster_image_tag" "$exercise_dir/broadcaster"
docker push "$broadcaster_image_tag"
docker push "$app_image_tag"
docker push "$server_image_tag"

cd "$exercise_dir/manifests/base"
kustomize edit set image \
  APP/IMAGE="$app_image_tag" \
  SERVER/IMAGE="$server_image_tag" \
  BROADCASTER/IMAGE="$broadcaster_image_tag"
kustomize build . | kubectl apply -k "../${DEPLOY_ENV:-stage}"
kubectl -n "$namespace" get serviceaccount "$storage_ksa"

storage_principal="principal://iam.googleapis.com/projects/${PROJECT_NUMBER}/locations/global/workloadIdentityPools/${PROJECT_ID}.svc.id.goog/subject/ns/${namespace}/sa/${storage_ksa}"
gcloud storage buckets add-iam-policy-binding "gs://${storage_bucket}" \
  --role=roles/storage.objectUser \
  --member="$storage_principal" \
  --condition=None

kubectl -n "$namespace" rollout status statefulset todo-app-db-sset --timeout=5m
kubectl -n "$namespace" rollout status deployment "$app_deployment" --timeout=5m
kubectl -n "$namespace" rollout status deployment "$server_deployment" --timeout=5m
kubectl -n "$namespace" rollout status deployment broadcaster --timeout=5m
kubectl -n "$namespace" get services -o wide
