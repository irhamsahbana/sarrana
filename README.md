# Sarrana

## Overview

Sarrana is a hyperlocal community platform designed to connect users with their local community, discover services, and find events nearby. The application acts as a unified hub for community interaction, local commerce, and event discovery.

### Problem Statement

In an increasingly digital world, it's often difficult for individuals to genuinely connect with their local community. Small business owners and individual service providers also face challenges in effectively reaching a local audience. The need for a platform that unifies community interaction, local commerce, and event information is pressing to bridge this gap.

### The Proposed Solution

Sarrana provides a centralized platform where users can:

- Connect with each other within the community.
- Discover and promote local events, tutoring services, and more.
- Interact with local businesses and service providers.

For business owners, Sarrana offers tools to create and manage business profiles, reach potential customers, and build a strong online presence at the local level.

### Key Features

- **User Management:** Secure registration, authentication, and profile management.
- **Diverse Listing Types:**
  - **Community Listings:** For general announcements and interactions.
  - **Tutor Listings:** A dedicated section for educational services.
  - **Event Listings:** To promote and discover local events with RSVP functionality.
  - **Business & Commercial Listings:** A comprehensive directory for local businesses and commercial services.
- **E-commerce & Payments:** Integrated payment system powered by Stripe for various plans, services, and listing promotions.
- **Search & Discovery:** Advanced search functionality using Typesense to easily find users, businesses, and listings.
- **Real-time Communication:** In-app messaging for direct and group conversations.
- **Notifications:** Push notifications via Firebase Cloud Messaging to keep users engaged.
- **Content Moderation:** Reporting and moderation system to ensure a safe community environment.
- **Business Tools:** Features for businesses to manage their profiles, services, plans, and customer reviews.

### Tech Stack

- **Backend:** Go
- **Database:** PostgreSQL
- **Search Engine:** Typesense
- **Payment Gateway:** Stripe
- **Notifications:** Firebase Cloud Messaging (FCM)
- **SMS & Communication:** Twilio
- **File Storage:** DigitalOcean Spaces
- **CI/CD:** Jenkins
- **Containerization:** Docker

## Developer Guide

### General Rules

- We use conventional commits to deal with git commits: <https://www.conventionalcommits.org>
- Use `feat: commit message` to do git commit related to feature.
- Use `refactor: commit message` to do git commit related to code refactorings.
- Use `fix: commit message` to do git commit related to bugfix.
- Use `test: commit message` to do git commit related to test files.
- Use `docs: commit message` to do git commit related to documentations (including README.md files).
- Use `style: commit message` to do git commit related to code style.

- Use git-chglog <https://github.com/git-chglog/git-chglog> to generate changelog (CHANGELOG.md) before merging to release branch.

### Branching Strategy

- Keep your branch strategy simple. Build your strategy from these three concepts:
- Use feature branches for all new features and bug fixes.
- Merge feature branches into the main branch using pull requests.
- Keep a high quality, up-to-date main branch.

#### Use feature branches for your work

Develop your features and fix bugs in feature branches based off your main branch. These branches are also known as
topic branches. Feature branches isolate work in progress from the completed work in the main branch. Git branches are
inexpensive to create and maintain. Even small fixes and changes should have their own feature branch.

<!-- <p align="left"><img src="./featurebranching.png" width="360"></p> -->

#### Name your feature branches by convention

- Use a consistent naming convention for your feature branches to identify the work done in the branch. You can also include other information in the branch name, such as who created the branch.

- Some suggestions for naming your feature branches:
  - users/username/description
  - users/username/workitem
  - bugfix/description
  - feature/feature-name
  - feature/feature-area/feature-name
  - hotfix/description

#### Use release branches

- Create a release branch from the main branch when you get close to your release or other milestone, such as the end of
  a sprint. Give this branch a clear name associating it with the release, for example release/20.
- Create branches to fix bugs from the release branch and merge them back into the release branch in a pull request

<!-- <p align="left"><img src="./releasebranching_release.png" width="360"></p> -->
