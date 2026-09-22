# Scenarios — Cards (52-deck, unique, tap-to-place)

Scenario: Server generates unique cards
  Given the user requests type "cards" with length 6
  When the server creates the round
  Then the API returns 6 unique codes from ranks "2..10,J,Q,K,A" and suits "S,H,D,C"

Scenario: User places cards from deck pool
  Given a cards round Recall phase shows 6 empty slots and a 52-card pool minus nothing
  When they tap "7S" then "KH" in the pool
  Then the app fills slot 1 with "7S" and slot 2 with "KH" and removes both from the pool

Scenario: User recalls cards correctly
  Given a cards round with expected ["AS","10H","KD","7S","2C","QH"] is in Recall phase
  When they place all 6 in order and press "Check"
  Then the app displays "Success" with all slots highlighted green

Scenario: User recalls cards with an error
  Given a cards round with expected ["AS","10H","KD","7S","2C","QH"] is in Recall phase
  When they submit ["AS","10H","KD","7S","2C","JH"] and press "Check"
  Then the app displays "Try again" with position 6 highlighted red and the correct card row shown

Scenario: User returns a placed card to the pool
  Given a cards round Recall phase has slot 1 filled with "AS"
  When they tap slot 1
  Then the app clears slot 1 and returns "AS" to the pool
